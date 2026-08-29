package models

import (
	"reflect"
	"testing"
)

func TestMonetaryFieldsUseInt64(t *testing.T) {
	t.Parallel()

	tests := []struct {
		model any
		field string
	}{
		{model: Product{}, field: "Price"},
		{model: Transaction{}, field: "Total"},
		{model: Transaction{}, field: "CashReceived"},
		{model: Transaction{}, field: "ChangeAmount"},
		{model: TransactionItem{}, field: "UnitPrice"},
		{model: TransactionItem{}, field: "Subtotal"},
		{model: AnalyticsPeriod{}, field: "Revenue"},
		{model: DailyRevenue{}, field: "Revenue"},
		{model: TopSellingProduct{}, field: "Revenue"},
		{model: AnalyticsSummary{}, field: "TotalRevenue"},
		{model: TransactionListItem{}, field: "TotalAmount"},
	}

	for _, test := range tests {
		modelType := reflect.TypeOf(test.model)
		field, found := modelType.FieldByName(test.field)
		if !found {
			t.Fatalf("%s.%s does not exist", modelType.Name(), test.field)
		}
		if field.Type.Kind() != reflect.Int64 {
			t.Errorf("%s.%s must use int64, got %s", modelType.Name(), test.field, field.Type)
		}
	}
}
