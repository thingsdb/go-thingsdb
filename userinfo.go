package thingsdb

type Privilege struct {
	Privileges string `msgpack:"privileges" json:"privileges"`
	Scope      string `msgpack:"scope" json:"scope"`
}

type TokenStatus string

const (
	TokenStatusOK      TokenStatus = "OK"
	TokenStatusExpired TokenStatus = "EXPIRED"
)

type Token struct {
	CreatedOn      string      `msgpack:"created_on" json:"created_on"`
	Key            string      `msgpack:"key" json:"key"`
	Description    *string     `msgpack:"description" json:"description"`
	ExpirationTime string      `msgpack:"expiration_time" json:"expiration_time"` // "never" or RFC3339 timestamp e.g. "2026-12-05T15:55:53Z"
	Status         TokenStatus `msgpack:"status" json:"status"`
}

type Whitelists struct {
	Procedures []string `msgpack:"procedures" json:"procedures"`
	Rooms      []string `msgpack:"rooms" json:"rooms"`
}

type UserInfo struct {
	Name        string      `msgpack:"name" json:"name"`
	HasPassword bool        `msgpack:"has_password" json:"has_password"`
	Access      []Privilege `msgpack:"access" json:"access"`
	CreatedAt   int64       `msgpack:"created_at" json:"created_at"`
	Tokens      []Token     `msgpack:"tokens" json:"tokens"`
	UserID      int64       `msgpack:"user_id" json:"user_id"`
	Whitelists  Whitelists  `msgpack:"whitelists" json:"whitelists"`
}
