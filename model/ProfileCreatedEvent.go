package model

type Profile struct {
	ID           string       `json:"id"`
	FullName     string       `json:"fullName"`
	Username     string       `json:"username"`
	Email        string       `json:"email"`
	ProfileURL   *string      `json:"profileUrl,omitempty"`
}
