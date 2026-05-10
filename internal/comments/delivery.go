package comments

import "github.com/labstack/echo/v4"

type Handlers interface {
	Create() echo.HandlerFunc
	Update() echo.HandlerFunc
	Delete() echo.HandlerFunc
	GetByID() echo.HandlerFunc
	GetPublicByNewsID() echo.HandlerFunc
	GetMine() echo.HandlerFunc
	GetAllForAdmin() echo.HandlerFunc
	UpdateStatus() echo.HandlerFunc
}
