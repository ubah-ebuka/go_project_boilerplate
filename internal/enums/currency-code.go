package enums

type CurrencyCode string

const (
	NGN CurrencyCode = "NGN"
	USD CurrencyCode = "USD"
)

var CurrencyCodeOptions = [...]CurrencyCode{NGN, USD}
