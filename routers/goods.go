package routers

import (
	"net/http"
	"scalper/services"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func GoodRouters(r *gin.RouterGroup, svc *services.GoodsService, logger *zap.Logger) {
	router := r.Group("goods")

	router.GET("", func(ctx *gin.Context) {
		goods, err := svc.ListGoods(ctx)
		logger.Info("routers %v, %v", zap.Any("goods", goods), zap.Error(err))
		if err != nil {
			ctx.Set("app_error", err)
			ctx.Abort()
			return
		}
		ctx.JSON(http.StatusOK, goods)
	})
}
