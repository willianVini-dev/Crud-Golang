package err

import "net/http"

type Err struct {
	Message string   `json:"message"`
	Erro    string   `json:"erro"`
	Code    int      `json:"code"`
	Causes  []Causes `json:"causes"`
}

type Causes struct {
	Fild    string `json:"field"`
	Message string `json:"message"`
}

// NewErr cria e retorna um novo erro customizado do tipo *Err.
//
// Ela recebe:
//   - message: mensagem principal do erro (string)
//   - erro: tipo ou descrição interna do erro (string)
//   - code: código numérico associado ao erro (int)
//   - causes: lista de causas adicionais do erro ([]Causes)
//
// Retorna um ponteiro (*Err) para a struct Err, permitindo:
//  1. Evitar cópias desnecessárias da struct.
//  2. Modificar o erro depois de criado.
//  3. Ser compatível com métodos de ponteiro (por exemplo, Error()) e a interface error.
//
// O uso do &Err{...} significa "criar a struct e retornar um ponteiro para ela".
func NewErr(message string, erro string, code int, causes []Causes) *Err {
	return &Err{
		Message: message,
		Erro:    erro,
		Code:    code,
		Causes:  causes,
	}
}

func NewBadRequestErr(message string) *Err {
	return &Err{
		Message: message,
		Erro:    "bad_request",
		Code:    http.StatusBadRequest,
	}
}

func NewBadRequestValidationErr(message string, causes []Causes) *Err {
	return &Err{
		Message: message,
		Erro:    "bad_request_validation",
		Code:    http.StatusBadRequest,
		Causes:  causes,
	}
}

func NewInternalServerErr(message string) *Err {
	return &Err{
		Message: message,
		Erro:    "internal_server_error",
		Code:    http.StatusInternalServerError,
	}
}

func NewForbiddenErr(message string) *Err {
	return &Err{
		Message: message,
		Erro:    "forbidden",
		Code:    http.StatusForbidden,
	}
}

func (r *Err) Error() string {
	return r.Message
}
