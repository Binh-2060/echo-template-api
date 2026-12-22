package example

// CreateRequest is the JSON body for POST /examples/new.
type CreateRequest struct {
	Title string `json:"title" validate:"required,notblank"`
}

// Response is the example JSON returned to clients.
type Response struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

func toResponse(ex Example) Response {
	return Response{ID: ex.ID, Title: ex.Title}
}
