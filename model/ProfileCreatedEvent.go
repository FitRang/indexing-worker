package model

type Profile struct {
	ID           string       `json:"id"`
	FullName     string       `json:"fullName"`
	Username     string       `json:"username"`
	ProfileURL   *string      `json:"profileUrl,omitempty"`
}
