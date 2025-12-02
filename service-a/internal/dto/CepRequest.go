package dto

// CepRequest represents the payload required by service-a to proxy CEP lookups.
type CepRequest struct {
	Cep string `json:"cep"`
}
