package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/mapprotocol/filter/internal/api/service"
	"github.com/mapprotocol/filter/internal/api/stream"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

type Project struct {
	srv service.ProjectSrv
}

func NewProject(db *gorm.DB) *Project {
	return &Project{srv: service.NewProSrv(db)}
}

// Add 创建项目
//
//	@Summary		创建项目
//	@Description	name 必填，desc 可选。库表对 name 没有唯一约束，同名可以重复创建。成功时 data 为 null，不返回新项目 id，需要 id 请再调 GET /v1/project
//	@Tags			project
//	@Accept			json
//	@Produce		json
//	@Param			body	body		stream.AddProjectReq	true	"项目信息"
//	@Success		200		{object}	stream.CommonResp		"code=200 成功；业务失败也是 HTTP 200，code=500，message 为原因"
//	@Failure		401	{object}	stream.CommonResp	"不在 IP 白名单且未带有效 API Key"
//	@Security		ApiKeyAuth
//	@Security		BearerAuth
//	@Router			/v1/project [post]
func (p *Project) Add(c *gin.Context) {
	var req stream.AddProjectReq

	if err := c.ShouldBindJSON(&req); err != nil {
		WriteResponse(c, err, nil)
		return
	}

	if req.Name == "" {
		WriteResponse(c, errors.New("param  name is empty"), nil)
		return
	}

	err := p.srv.Add(c, &req)
	if err != nil {
		WriteResponse(c, errors.Wrap(err, "add project failed"), nil)
		return
	}
	WriteResponse(c, nil, nil)
}

// Get 按名称查询项目
//
//	@Summary		查询项目
//	@Description	参数从 JSON body 读取（GET 带 body），Swagger UI 和浏览器发不出，请用 curl -X GET -H 'Content-Type: application/json' -d '{"name":"..."}'。
//	@Description	name 必填，id 可选（同时给时两者都要匹配）；同名有多个时返回 id 最小的；查不到时 code=500，message 含 record not found
//	@Tags			project
//	@Accept			json
//	@Produce		json
//	@Param			body	body		stream.GetProjectReq							true	"查询条件"
//	@Success		200		{object}	stream.CommonResp{data=stream.GetProjectResp}	"code=200 成功；业务失败也是 HTTP 200，code=500，message 为原因"
//	@Failure		401	{object}	stream.CommonResp	"不在 IP 白名单且未带有效 API Key"
//	@Security		ApiKeyAuth
//	@Security		BearerAuth
//	@Router			/v1/project [get]
func (p *Project) Get(c *gin.Context) {
	var req stream.GetProjectReq

	if err := c.ShouldBindJSON(&req); err != nil {
		WriteResponse(c, err, nil)
		return
	}

	if req.Name == "" {
		WriteResponse(c, errors.New("param  name is empty"), nil)
		return
	}

	ret, err := p.srv.Get(c, &req)
	if err != nil {
		WriteResponse(c, errors.Wrap(err, "add project failed"), nil)
		return
	}
	WriteResponse(c, nil, ret)
}
