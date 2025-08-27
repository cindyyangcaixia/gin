package middlewares

import (
	"bytes"
	"encoding/json"
	"net/http"
	"scalper/errors"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type responseWriter struct {
	gin.ResponseWriter
	body   *bytes.Buffer
	status int
}

func (w *responseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return len(b), nil
	// return w.ResponseWriter.Write(b)
}

func (w *responseWriter) WriteHeader(code int) {
	w.status = code
}

func writeJsonResponse(ctx *gin.Context, logger *zap.Logger, status int, code int, message string, data interface{}, writer gin.ResponseWriter) {
	formatted := gin.H{
		"code":    code,
		"message": message,
		"data":    data,
	}

	// logger.Info(
	// 	"Preparing to write JSON response",
	// 	zap.Int("status", status),
	// 	zap.Any("formatted", formatted),
	// 	zap.Any("headers", writer.Header()),
	// 	zap.Bool("written", writer.Written()),
	// )
	writer.Header().Set("Content-Type", "application/json")
	writer.Header().Del("Content-Length")
	writer.WriteHeader(status)
	if err := json.NewEncoder(writer).Encode(formatted); err != nil {
		logger.Error("Failed to encode response", zap.Error(err), zap.Int("code", code))
		return
	}

	// if flusher, ok := writer.(http.Flusher); ok {
	// 	flusher.Flush()
	// }

	// logger.Info("response formatted", zap.Int("status", status), zap.Int("code", code), zap.String("message", message))

	logger.Info(
		"Response",
		zap.String("level", "info"),
		zap.Int("status", status),
		zap.Int("code", code),
		zap.String("message", message),
		zap.Any("headers", writer.Header()),
	)
}

func ResponseFormatter(logger *zap.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {

		writer := &responseWriter{body: bytes.NewBuffer(nil), ResponseWriter: ctx.Writer}
		ctx.Writer = writer

		ctx.Next()

		if appErr, exists := ctx.Get("app_error"); exists {
			if err, ok := appErr.(*errors.AppError); ok {
				// ctx.Error(err.Err)
				// logger.Info("format error", zap.Int("status", ctx.Writer.Status()), zap.Int("code", err.Code), zap.String("message", err.Message), zap.Int("s", err.Status))
				writeJsonResponse(ctx, logger, err.Status, err.Code, err.Message, nil, writer.ResponseWriter)
				return
			}

			writeJsonResponse(ctx, logger, http.StatusInternalServerError, errors.ErrCodeInternalServer,
				errors.ErrorMessages[errors.ErrCodeInternalServer], nil, writer.ResponseWriter)
			return
		}

		var data interface{}
		if err := json.Unmarshal(writer.body.Bytes(), &data); err != nil {
			writeJsonResponse(ctx, logger, http.StatusInternalServerError, errors.ErrCodeInternalServer,
				errors.ErrorMessages[errors.ErrCodeInternalServer], nil, writer.ResponseWriter)
			return
		}

		if ctx.Writer.Status() >= http.StatusBadRequest {
			writeJsonResponse(ctx, logger, ctx.Writer.Status(), ctx.Writer.Status(), http.StatusText(ctx.Writer.Status()), data, writer.ResponseWriter)
			return
		}

		logger.Info("format", zap.Any("res", data))
		writeJsonResponse(ctx, logger, ctx.Writer.Status(), 0, "Success", data, writer.ResponseWriter)
	}
}
