package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/mapprotocol/filter/internal/api/service"
	"github.com/mapprotocol/filter/internal/api/stream"
	"github.com/mapprotocol/filter/internal/pkg/constant"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

type Event struct {
	srv service.EventSrv
}

func NewEvent(db *gorm.DB) *Event {
	return &Event{srv: service.NewMysqlEventSrv(db)}
}

// Add 注册要监听的事件
//
//	@Summary		注册事件
//	@Description	project_id、address（不能是零地址）、format 必填；topic 由 format 计算，不用传。
//	@Description	chain_id 不传表示所有链都监听；block_number 不传为 latest（从当前高度开始），传十进制高度时 filter 会从该高度补扫到当前进度，此时必须同时传 chain_id。
//	@Description	不校验 project_id 是否存在，也不去重：同一链、地址、签名重复提交会生成重复记录。新事件在 filter 下一轮刷新（约 30 秒）后生效。成功时 data 为 null
//	@Tags			event
//	@Accept			json
//	@Produce		json
//	@Param			body	body		stream.AddEventReq	true	"事件定义"
//	@Success		200		{object}	stream.CommonResp	"code=200 成功；业务失败也是 HTTP 200，code=500，message 为原因"
//	@Failure		401	{object}	stream.CommonResp	"不在 IP 白名单且未带有效 API Key"
//	@Security		ApiKeyAuth
//	@Security		BearerAuth
//	@Router			/v1/event [post]
func (p *Event) Add(c *gin.Context) {
	var req stream.AddEventReq
	if err := c.ShouldBindJSON(&req); err != nil {
		WriteResponse(c, err, nil)
		return
	}

	if req.Format == "" {
		WriteResponse(c, errors.New("param format is empty"), nil)
		return
	}
	if req.Address == "" || req.Address == constant.ZeroAddress.String() {
		WriteResponse(c, errors.New("param address is empty"), nil)
		return
	}
	if req.ProjectId == 0 {
		WriteResponse(c, errors.New("param project is zero"), nil)
		return
	}
	if req.BlockNumber != "" && req.ChainId == 0 {
		WriteResponse(c, errors.New("appoint blockNumber must appoint chain_id"), nil)
		return
	}

	err := p.srv.Add(c, &req)
	if err != nil {
		WriteResponse(c, errors.Wrap(err, "add Event failed"), nil)
		return
	}
	WriteResponse(c, nil, nil)
}

// Get 查询单个事件
//
//	@Summary		查询事件
//	@Description	参数从 JSON body 读取（GET 带 body），Swagger UI 和浏览器发不出，请用 curl -X GET -H 'Content-Type: application/json' -d '{"id":1}'。
//	@Description	id、project_id、format、topic 都是可选的精确匹配条件，给几个按几个过滤，返回匹配的第一条（id 最小）；都不给时返回表里第一条。查不到时 code=500，message 含 record not found
//	@Tags			event
//	@Accept			json
//	@Produce		json
//	@Param			body	body		stream.GetEventReq							true	"查询条件"
//	@Success		200		{object}	stream.CommonResp{data=stream.GetEventResp}	"code=200 成功；业务失败也是 HTTP 200，code=500，message 为原因"
//	@Failure		401	{object}	stream.CommonResp	"不在 IP 白名单且未带有效 API Key"
//	@Security		ApiKeyAuth
//	@Security		BearerAuth
//	@Router			/v1/event [get]
func (p *Event) Get(c *gin.Context) {
	var req stream.GetEventReq
	if err := c.ShouldBindJSON(&req); err != nil {
		WriteResponse(c, err, nil)
		return
	}

	ret, err := p.srv.Get(c, &req)
	if err != nil {
		WriteResponse(c, errors.Wrap(err, "get Event failed"), nil)
		return
	}
	WriteResponse(c, nil, ret)
}

// Delete 删除事件
//
//	@Summary		删除事件
//	@Description	按 id 物理删除这一行；id 不存在也返回成功。已经在运行的 filter 不会因此停止监听这个事件，要停止需重启 filter
//	@Tags			event
//	@Accept			json
//	@Produce		json
//	@Param			body	body		stream.DelEventReq	true	"id 必填"
//	@Success		200		{object}	stream.CommonResp	"code=200 成功；业务失败也是 HTTP 200，code=500，message 为原因"
//	@Failure		401	{object}	stream.CommonResp	"不在 IP 白名单且未带有效 API Key"
//	@Security		ApiKeyAuth
//	@Security		BearerAuth
//	@Router			/v1/event [delete]
func (p *Event) Delete(c *gin.Context) {
	var req stream.DelEventReq
	if err := c.ShouldBindJSON(&req); err != nil {
		WriteResponse(c, err, nil)
		return
	}
	if req.Id == 0 {
		WriteResponse(c, errors.New("param event id is zero"), nil)
		return
	}

	err := p.srv.Del(c, &req)
	if err != nil {
		WriteResponse(c, errors.Wrap(err, "del Event failed"), nil)
		return
	}
	WriteResponse(c, nil, nil)
}

// List 按 id 游标查询事件
//
//	@Summary		事件列表
//	@Description	返回 id 大于参数 id 的事件，按 project_id / format / topic 精确过滤。
//	@Description	注意：limit 没有默认值，不传或传 0 时 list 为空（total 仍是满足条件的总数）；offset 当前未生效，返回体里的 page 只是原样回显 offset
//	@Tags			event
//	@Produce		json
//	@Param			id			query		int		true	"游标，必填且非 0：只返回 id 大于它的事件（要从头查就传 1，但 id=1 本身取不到）"
//	@Param			limit		query		int		true	"条数，必须传正数"
//	@Param			project_id	query		int		false	"项目 id"
//	@Param			format		query		string	false	"事件签名，如 MessageOut(bytes32,uint256,bytes)"
//	@Param			topic		query		string	false	"事件 topic（0x 开头的 32 字节哈希）"
//	@Param			offset		query		int		false	"当前未生效"
//	@Success		200			{object}	stream.CommonResp{data=stream.EventListResp}	"code=200 成功；业务失败也是 HTTP 200，code=500，message 为原因"
//	@Failure		401	{object}	stream.CommonResp	"不在 IP 白名单且未带有效 API Key"
//	@Security		ApiKeyAuth
//	@Security		BearerAuth
//	@Router			/v1/event/list [get]
func (p *Event) List(c *gin.Context) {
	var req stream.EventListReq
	if err := c.ShouldBind(&req); err != nil {
		WriteResponse(c, err, nil)
		return
	}
	if req.Id == 0 {
		WriteResponse(c, errors.New("Param event id is zero"), nil)
		return
	}

	ret, err := p.srv.List(c, &req)
	if err != nil {
		WriteResponse(c, errors.Wrap(err, "Get Event list failed"), nil)
		return
	}
	WriteResponse(c, nil, ret)
}
