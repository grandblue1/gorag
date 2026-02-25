package schemas

import "time"

type ProcessingJob struct {
	ID        string    `json:"id" db:"id"`
	Content   *string   `json:"content" db:"content"` // nullable: NULL when submitted
	Status    string    `json:"status" db:"status"`
	ErrorMsg  *string   `json:"error_msg" db:"error_msg"` // nullable
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
