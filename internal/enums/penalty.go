package enums

type Penalty string

const (
	SUSPEND_USER_ACCOUNT Penalty = "suspend-user-account"
)

var PenaltyOptions = [...]Penalty{SUSPEND_USER_ACCOUNT}
