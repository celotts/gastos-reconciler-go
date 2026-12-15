package tenant

import "time"

type Tenant struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	RFC       string    `json:"rfc"`
	CreatedAt time.Time `json:"created_at"`
}
