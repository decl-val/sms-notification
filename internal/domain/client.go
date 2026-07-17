package domain

type Client struct {
	ID        uint
	Balance   uint
	Username  string
	Token     string
	IsVip     bool
	IsExpress bool
	IsActive  bool
}

func (c Client) IsDomain() bool {
	return true
}
