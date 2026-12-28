package payment

import (
	"encoding/json"
	"fmt"
	"testing"

	yoopayment "github.com/rvinnie/yookassa-sdk-go/yookassa/payment"
)

func TestStatusString(t *testing.T) {
	for _, status := range []yoopayment.Status{
		yoopayment.Pending, yoopayment.WaitingForCapture,
		yoopayment.Succeeded, yoopayment.Canceled, "", "future_status",
	} {
		var s fmt.Stringer = status
		if got := s.String(); got != string(status) {
			t.Errorf("Status(%q).String() = %q", string(status), got)
		}
		data, err := json.Marshal(status)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := string(data), fmt.Sprintf("%q", string(status)); got != want {
			t.Errorf("JSON = %s, want %s", got, want)
		}
	}
}
