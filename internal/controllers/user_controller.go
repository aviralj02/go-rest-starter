package controllers

import (
	"go-rest-starter/internal/services"
	"go-rest-starter/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	service services.UserService
}

func NewUserController(service services.UserService) *UserController {
	return &UserController{service: service}
}


func (ctrl *UserController) List(c *gin.Context) {
	users, err := ctrl.service.GetAll()
	if err != nil {
		response.InternalError(c, err)
		return
	}
	response.OK(c, users)
}

func (ctrl *UserController) GetByID(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		response.BadRequest(c, err)
		return
	}

	user, err := ctrl.service.GetByID(id)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.OK(c, user)
}

func (ctrl *UserController) Create(c *gin.Context) {
	var input services.CreateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, err)
		return
	}

	user, err := ctrl.service.Create(input)
	if err != nil {
		response.BadRequest(c, err)
		return
	}
	response.Created(c, user)
}

func (ctrl *UserController) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		response.BadRequest(c, err)
		return
	}

	var input services.UpdateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, err)
		return
	}

	user, err := ctrl.service.Update(id, input)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.OK(c, user)
}

func (ctrl *UserController) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		response.BadRequest(c, err)
		return
	}

	if err := ctrl.service.Delete(id); err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.NoContent(c)
}

func parseID(c *gin.Context) (uint, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	return uint(id), err
}
