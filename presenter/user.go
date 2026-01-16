package presenter

import (
	"net/http"

	"doa-ibucuy/model"
	"doa-ibucuy/view"
)

// UserPresenter struct
type UserPresenter struct {
	UserModel *model.UserModel
}

// NewUserPresenter constructor
func NewUserPresenter(userModel *model.UserModel) *UserPresenter {
	return &UserPresenter{
		UserModel: userModel,
	}
}

// Ping endpoint health check
func (p *UserPresenter) Ping(w http.ResponseWriter) {
	view.RenderPing(w)
}

// GetUsers ambil data user
func (p *UserPresenter) GetUsers(w http.ResponseWriter) {
	users, err := p.UserModel.GetAll()
	if err != nil {
		view.RenderError(w, err)
		return
	}

	view.RenderUsers(w, users)
}
