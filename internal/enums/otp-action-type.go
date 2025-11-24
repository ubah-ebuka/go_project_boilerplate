package enums

type OtpActionType string

const (
	RESET_PASSWORD     OtpActionType = "reset-password"
	EMAIL_VERIFICATION OtpActionType = "email-verification"
	PHONE_VERIFICATION OtpActionType = "phone-verification"
)

var OtpActionTypeOptions = [...]OtpActionType{RESET_PASSWORD, EMAIL_VERIFICATION, PHONE_VERIFICATION}
