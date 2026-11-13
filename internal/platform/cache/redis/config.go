package redis

type Config struct {
	Address, Username, Password string
	Database                    int
}
