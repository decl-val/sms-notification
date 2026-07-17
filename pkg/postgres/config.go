package postgres

type Config struct {
	Username     string
	Password     string
	Host         string
	Port         int
	DatabaseName string
	Timezone     string
}
