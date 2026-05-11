// Package controller handles HTTP requests and responses.
// Controllers are the entry point for all HTTP traffic.
// They translate HTTP into service calls, and service results into HTTP responses.
//
// Spring Boot equivalent:
//
//	@RestController
//	@RequestMapping("/api/v1/orders")
//	public class OrderController { ... }
//
// Controller responsibilities (ONLY these, nothing else):
//  1. Parse incoming request (body, params, query)
//  2. Call the service
//  3. Send the response
//
// Controllers do NOT contain business logic.
// Controllers do NOT talk to the database.
// Controllers do NOT know how data is stored.
package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	apperrors "github.com/RajUjjwal30/order-service/internal/apperrors"
	"github.com/RajUjjwal30/order-service/internal/model"
	"github.com/RajUjjwal30/order-service/internal/service"
)

// OrderController handles all HTTP requests for orders.
//
// Spring Boot equivalent:
//
//	@RestController
//	@RequestMapping("/api/v1/orders")
//	public class OrderController {
//	    private final OrderService orderService;
//
//	    public OrderController(OrderService orderService) {
//	        this.orderService = orderService;
//	    }
//	}
type OrderController struct {
	service service.OrderService
	// Depends on SERVICE INTERFACE, not the implementation.
	// Controller has no idea how orders are created internally.

	logger *zap.Logger
}

// NewOrderController creates a controller instance.
// Called once in main.go during application startup.
//
// Spring Boot equivalent:
//
//	Constructor injection with @RequiredArgsConstructor (Lombok)
//	or manually:
//	@Autowired
//	public OrderController(OrderService orderService) { ... }
func NewOrderController(svc service.OrderService, logger *zap.Logger) *OrderController {
	return &OrderController{
		service: svc,
		logger:  logger,
	}
}

// RegisterRoutes registers all order-related routes on the Gin router.
// Called once in main.go.
// Keeping route registration in the controller keeps routes close to handlers.
//
// Spring Boot equivalent:
//
//	@GetMapping("/{id}")
//	@PostMapping("")
//	annotations on each method — Spring reads them at startup
//
// Gin requires explicit registration — more verbose but no magic.
func (c *OrderController) RegisterRoutes(rg *gin.RouterGroup) {
	orders := rg.Group("/orders")
	{
		orders.POST("", c.CreateOrder)
		// POST /api/v1/orders → create a new order

		orders.GET("/:id", c.GetOrder)
		// GET /api/v1/orders/:id → get one order by ID
		// :id is a path variable, like @PathVariable in Spring Boot

		orders.GET("", c.GetUserOrders)
		// GET /api/v1/orders?user_id=xxx → get all orders for a user
		// uses query parameter, like @RequestParam in Spring Boot

		orders.PATCH("/:id/status", c.UpdateOrderStatus)
		// PATCH /api/v1/orders/:id/status → update status only
		// PATCH is correct here (partial update), not PUT (full replacement)
	}
}

// CreateOrder handles POST /api/v1/orders
//
// Spring Boot equivalent:
//
//	@PostMapping
//	@ResponseStatus(HttpStatus.CREATED)
//	public OrderResponse createOrder(@RequestBody @Valid CreateOrderRequest request) {
//	    return orderService.createOrder(request);
//	}
func (c *OrderController) CreateOrder(ctx *gin.Context) {
	var req model.CreateOrderRequest

	// ShouldBindJSON reads the request body and validates it.
	// It checks all binding tags: required, gt=0, etc.
	//
	// Spring Boot equivalent:
	//   @RequestBody @Valid CreateOrderRequest request
	//   @Valid triggers Bean Validation (javax.validation)
	//   MethodArgumentNotValidException is thrown on failure
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.logger.Warn("invalid create order request", zap.Error(err))
		respondWithError(ctx, apperrors.BadRequest(err.Error()))
		return
		// return stops this function immediately.
		// Without return, code below would also execute — wrong.
		// Spring Boot throws an exception which unwinds the call stack.
		// Go uses explicit return — you control the flow.
	}

	response, err := c.service.CreateOrder(ctx.Request.Context(), &req)
	// ctx.Request.Context() extracts the Go context from the HTTP request.
	// This context is cancelled if the client disconnects.
	// Passing it to the service and repository means DB queries are cancelled too.
	// Spring Boot: request-scoped context is handled by the framework implicitly.
	// Go: you pass context explicitly everywhere — it is a feature, not a burden.

	if err != nil {
		c.logger.Error("failed to create order", zap.Error(err))
		respondWithError(ctx, err)
		return
	}

	// 201 Created is the semantically correct status for resource creation.
	// Spring Boot: @ResponseStatus(HttpStatus.CREATED)
	ctx.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    response,
	})
}

// GetOrder handles GET /api/v1/orders/:id
//
// Spring Boot equivalent:
//
//	@GetMapping("/{id}")
//	public OrderResponse getOrder(@PathVariable String id) {
//	    return orderService.getOrder(id);
//	}
func (c *OrderController) GetOrder(ctx *gin.Context) {
	id := ctx.Param("id")
	// ctx.Param("id") reads the :id path variable from the URL.
	// GET /api/v1/orders/abc-123 → id = "abc-123"
	// Spring Boot: @PathVariable String id

	response, err := c.service.GetOrder(ctx.Request.Context(), id)
	if err != nil {
		respondWithError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    response,
	})
}

// GetUserOrders handles GET /api/v1/orders?user_id=xxx
//
// Spring Boot equivalent:
//
//	@GetMapping
//	public List<OrderResponse> getUserOrders(@RequestParam String userId) {
//	    return orderService.getUserOrders(userId);
//	}
func (c *OrderController) GetUserOrders(ctx *gin.Context) {
	userID := ctx.Query("user_id")
	// ctx.Query reads a query parameter from the URL.
	// GET /api/v1/orders?user_id=abc → userID = "abc"
	// Returns empty string if parameter is not present.
	// Spring Boot: @RequestParam String userId (throws if missing)

	if userID == "" {
		respondWithError(ctx, apperrors.BadRequest("user_id query parameter is required"))
		return
	}

	responses, err := c.service.GetUserOrders(ctx.Request.Context(), userID)
	if err != nil {
		respondWithError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    responses,
		"count":   len(responses),
	})
}

// UpdateOrderStatus handles PATCH /api/v1/orders/:id/status
//
// Spring Boot equivalent:
//
//	@PatchMapping("/{id}/status")
//	@ResponseStatus(HttpStatus.OK)
//	public void updateOrderStatus(
//	    @PathVariable String id,
//	    @RequestBody @Valid UpdateStatusRequest request) {
//	    orderService.updateOrderStatus(id, request);
//	}
func (c *OrderController) UpdateOrderStatus(ctx *gin.Context) {
	id := ctx.Param("id")

	var req model.UpdateStatusRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		respondWithError(ctx, apperrors.BadRequest(err.Error()))
		return
	}

	if err := c.service.UpdateOrderStatus(ctx.Request.Context(), id, &req); err != nil {
		respondWithError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "order status updated successfully",
	})
}

// ─── HELPERS ──────────────────────────────────────────────────────────────

// respondWithError is a single place that converts errors to HTTP responses.
// Every error goes through here — consistent error format across all endpoints.
//
// Spring Boot equivalent:
//
//	@ControllerAdvice
//	public class GlobalExceptionHandler {
//	    @ExceptionHandler(AppException.class)
//	    public ResponseEntity<?> handleAppException(AppException ex) {
//	        return ResponseEntity.status(ex.getCode()).body(new ErrorResponse(ex.getMessage()));
//	    }
//	}
//
// Spring Boot centralizes this in @ControllerAdvice.
// In Go, we centralize it in this helper function called by every controller method.
func respondWithError(ctx *gin.Context, err error) {
	var appErr *apperrors.AppError

	// errors.As checks if err (or anything it wraps) is an *apperrors.AppError.
	// It is like Java's: catch (AppError e) { ... }
	// If yes, appErr is populated with the specific AppError.
	if errors.As(err, &appErr) {
		ctx.JSON(appErr.Code, gin.H{
			"success": false,
			"error":   appErr.Message,
		})
		return
	}

	// Unknown error type — something unexpected happened.
	// Send 500. Never send the raw error message to client (may expose internals).
	ctx.JSON(http.StatusInternalServerError, gin.H{
		"success": false,
		"error":   "an internal error occurred",
	})
}
