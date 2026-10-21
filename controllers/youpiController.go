package controllers

import (
    "crypto/hmac"
    "crypto/sha256"
    "crypto/subtle"
    "delivery-backend/config"
    "delivery-backend/models"
    "encoding/hex"
    "encoding/json"
    "io"
    "math"
    "net/http"
    "os"
    "strings"

    "github.com/gin-gonic/gin"
)

// YoupiWebhook verifies YOUPI's HMAC-SHA256 signature over the exact raw request body.
// It is idempotent and refuses mismatched order amounts.
func YoupiWebhook(c *gin.Context) {
    secret := os.Getenv("YOUPI_WEBHOOK_SECRET")
    if secret == "" {
        c.JSON(http.StatusServiceUnavailable, gin.H{"error": "YOUPI webhook is not configured"})
        return
    }
    raw, err := io.ReadAll(c.Request.Body)
    if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":"Unable to read webhook body"}); return }
    supplied := strings.TrimSpace(c.GetHeader("X-Gateway-Signature"))
    mac := hmac.New(sha256.New, []byte(secret)); _, _ = mac.Write(raw)
    expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
    if len(supplied) != len(expected) || subtle.ConstantTimeCompare([]byte(supplied), []byte(expected)) != 1 {
        c.JSON(http.StatusUnauthorized, gin.H{"error":"Invalid webhook signature"}); return
    }
    var payload struct {
        Event string `json:"event"`
        OrderID string `json:"orderId"`
        Amount string `json:"amount"`
        AmountPaise int64 `json:"amountPaise"`
        UTR string `json:"utr"`
        PaymentID string `json:"paymentId"`
    }
    if err := json.Unmarshal(raw, &payload); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":"Invalid webhook JSON"}); return }
    if payload.Event != "SUCCESS" || payload.OrderID == "" { c.JSON(http.StatusOK, gin.H{"received":true, "ignored":true}); return }
    var order models.Order
    if err := config.DB.Where("id = ?", payload.OrderID).First(&order).Error; err != nil { c.JSON(http.StatusNotFound, gin.H{"error":"Order not found"}); return }
    amountPaise := int64(math.Round(order.TotalAmount * 100))
    if payload.AmountPaise != 0 && payload.AmountPaise != amountPaise { c.JSON(http.StatusConflict, gin.H{"error":"Payment amount does not match order"}); return }
    if order.PaymentStatus == "COMPLETED" { c.JSON(http.StatusOK, gin.H{"received":true, "alreadyProcessed":true}); return }
    if err := config.DB.Model(&models.Order{}).Where("id = ? AND \"paymentStatus\" != ?", order.ID, "COMPLETED").Updates(map[string]interface{}{"paymentStatus":"COMPLETED", "paymentMethod":"UPI"}).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error":"Could not update order"}); return
    }
    invalidateRevenueCache(order.HotelID)
    c.JSON(http.StatusOK, gin.H{"received":true})
}
