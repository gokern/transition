package transition_test

import (
	"errors"
	"fmt"

	"github.com/gokern/transition"
)

type orderState string

const (
	orderNew       orderState = "new"
	orderPaid      orderState = "paid"
	orderShipped   orderState = "shipped"
	orderCancelled orderState = "cancelled"
)

func orderTable() transition.Table[orderState] {
	return transition.New(map[orderState][]orderState{
		orderNew:       {orderPaid, orderCancelled},
		orderPaid:      {orderShipped, orderCancelled},
		orderShipped:   nil,
		orderCancelled: nil,
	})
}

func ExampleTable_Check() {
	fmt.Println(orderTable().Check(orderNew, orderPaid))

	err := orderTable().Check(orderShipped, orderCancelled)
	fmt.Println(errors.Is(err, transition.ErrForbidden))

	if forbidden, ok := errors.AsType[*transition.Error[orderState]](err); ok {
		fmt.Println(forbidden.From, "->", forbidden.To)
	}
	// Output:
	// <nil>
	// true
	// shipped -> cancelled
}

func ExampleTable_Terminal() {
	fmt.Println(orderTable().Terminal(orderShipped), orderTable().Terminal(orderNew))
	// Output: true false
}
