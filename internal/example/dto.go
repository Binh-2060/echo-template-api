package example

// CreateRequest is the JSON body for POST /examples/new.
type CreateRequest struct {
	Name string `json:"name" validate:"required,notblank"`
	Tel  string `json:"tel" validate:"required"`
}

// toInput converts the HTTP body to the service input.
func (r CreateRequest) toInput() CreateInput {
	return CreateInput{Name: r.Name, Tel: r.Tel}
}

// Response is the example JSON returned to clients.
type Response struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Tel  string `json:"tel"`
}

func toResponse(ex Example) Response {
	return Response{ID: ex.ID, Name: ex.Name, Tel: ex.Tel}
}
