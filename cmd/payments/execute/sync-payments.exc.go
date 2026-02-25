package payments_exc

import "crypto-gambling-admin/internal/service-control/payments-service/payments"

func SyncPaymentsFromServer() {
	err, newPaymentInserted := payments.SyncPaymentsFromServer()
	if err != nil {
		panic(err)
	}
	println("New payment inserted: ", newPaymentInserted)
}
