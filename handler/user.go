package handler

import (
	"strconv"

	"my-go-demo/pkg/response"
	"my-go-demo/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// GET /user?id=1
func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Query("id")
	if idStr == "" {
		response.Fail(c, response.CodeBadRequest, "missing id")
		return
	}
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "invalid id")
		return
	}
	id := uint(id64)

	user, err := h.svc.GetById(id)
	if err != nil {
		response.Fail(c, response.CodeNotFound, err.Error())
		return
	}

	response.Success(c, user)
}

// POST /user/create
type CreateUserReq struct {
	Name     string `json:"name" binding:"required"`
	Age      int    `json:"age"  binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req CreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "invalid params")
		return
	}

	user, err := h.svc.CreateUser(req.Name, req.Age)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, err.Error())
		return
	}

	response.Success(c, user)
}

// POST /user/update
type UpdateUserReq struct {
	ID   uint   `json:"id" binding:"required"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func (h *UserHandler) Update(c *gin.Context) {
	var req UpdateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, "invalid params")
		return
	}

	err := h.svc.UpdateUser(req.ID, req.Name, req.Age)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, err.Error())
		return
	}

	response.Success(c, "ok")
}

// GET /user/delete?id=1
func (h *UserHandler) Delete(c *gin.Context) {
	idStr := c.Query("id")
	if idStr == "" {
		response.Fail(c, response.CodeBadRequest, "missing id")
		return
	}
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "invalid id")
		return
	}
	id := uint(id64)

	err = h.svc.DeleteUser(id)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, err.Error())
		return
	}

	response.Success(c, "ok")
}

// GET /user/list
// GET /user/list?pageNum=1&pageSize=10
func (h *UserHandler) List(c *gin.Context) {
	pageNumStr := c.DefaultQuery("pageNum", "1")
	pageSizeStr := c.DefaultQuery("pageSize", "10")

	pageNum, err := strconv.Atoi(pageNumStr)
	if err != nil || pageNum <= 0 {
		pageNum = 1
	}
	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize <= 0 {
		pageSize = 10
	}
	// 防止被人传一个 999999 之类
	if pageSize > 100 {
		pageSize = 100
	}

	users, total, err := h.svc.ListUsers(pageNum, pageSize)
	if err != nil {
		response.Fail(c, response.CodeServerError, err.Error())
		return
	}

	type PageResult struct {
		List     interface{} `json:"list"`
		Total    int64       `json:"total"`
		PageNum  int         `json:"pageNum"`
		PageSize int         `json:"pageSize"`
	}

	resp := PageResult{
		List:     users,
		Total:    total,
		PageNum:  pageNum,
		PageSize: pageSize,
	}

	response.Success(c, resp)
}
