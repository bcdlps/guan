package enum

//go:generate guan ge -type=OrderStatus -pkg=enum
type OrderStatus int

const (
	StatusPending OrderStatus = iota + 1
	StatusPaid
	StatusShipped
)

var orderStatusNames = map[OrderStatus]string{
	StatusPending: "pending",
	StatusPaid:    "paid",
	StatusShipped: "shipped",
}
