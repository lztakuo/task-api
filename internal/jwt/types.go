package jwt

type header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type claims struct {
	Sub int   `json:"sub"`
	Exp int64 `json:"exp"`
}
