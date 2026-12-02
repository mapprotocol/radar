package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/mapprotocol/filter/internal/api/service"
	"github.com/mapprotocol/filter/internal/api/stream"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

// MaxIDResp 只用于文档：MaxID 实际返回 map[string]interface{}{"id": id}
type MaxIDResp struct {
	Id int64 `json:"id"`
}

type Mos struct {
	srv service.MosSrv
}

func NewMos(db *gorm.DB) *Mos {
	return &Mos{srv: service.NewMosSrv(db)}
}

// List 按游标拉取已匹配的事件日志
//
//	@Summary		事件日志列表
//	@Description	按 id 游标增量拉取：返回 id 大于参数 id 的记录，按 id 升序；拿本页最后一条的 id 作为下一页的 id。
//	@Description	注意：返回体里的 total 恒为 0（计数已关闭），翻页请以 list 是否为空为准
//	@Tags			mos
//	@Produce		json
//	@Param			project_id		query		int		true	"项目 id，必填且非 0"
//	@Param			topic			query		string	true	"事件 topic，多个用英文逗号分隔，必填：不传时只会用 event 表 id 最小的 100 个事件去匹配，结果不完整且不会报错"
//	@Param			chain_id		query		int		false	"链 id；不传则返回所有链"
//	@Param			id				query		int		false	"游标：只返回 id 大于它的记录；不传或 0 按 1 处理"
//	@Param			block_number	query		int		false	"只返回区块高度大于等于它的记录"
//	@Param			tx_hash			query		string	false	"交易 hash，精确匹配"
//	@Param			limit			query		int		false	"条数，1~100；不传、0 或大于 100 时按 10"
//	@Success		200				{object}	stream.CommonResp{data=stream.MosListResp}	"code=200 成功；业务失败也是 HTTP 200，code=500，message 为原因"
//	@Failure		401	{object}	stream.CommonResp	"不在 IP 白名单且未带有效 API Key"
//	@Security		ApiKeyAuth
//	@Security		BearerAuth
//	@Router			/v1/mos/list [get]
func (m *Mos) List(c *gin.Context) {
	var req stream.MosListReq
	if err := c.ShouldBind(&req); err != nil {
		WriteResponse(c, err, nil)
		return
	}
	if req.ProjectId == 0 {
		WriteResponse(c, errors.New("param project id is zero"), nil)
		return
	}

	ret, err := m.srv.List(c, &req)
	if err != nil {
		WriteResponse(c, errors.Wrap(err, "get Mos list failed"), nil)
		return
	}
	WriteResponse(c, nil, ret)
}

// MaxID 查询满足条件的最大日志 id
//
//	@Summary		最大日志 id
//	@Description	条件和 /v1/mos/list 相同（没有 limit），返回满足条件的最大记录 id；没有匹配记录时 data.id 为 0
//	@Tags			mos
//	@Produce		json
//	@Param			project_id		query		int		true	"项目 id，必填且非 0"
//	@Param			topic			query		string	true	"事件 topic，多个用英文逗号分隔，必填：不传时只会用 event 表 id 最小的 100 个事件去匹配，结果不完整且不会报错"
//	@Param			chain_id		query		int		false	"链 id；不传则不限链"
//	@Param			id				query		int		false	"只统计 id 大于它的记录；不传或 0 表示不限"
//	@Param			block_number	query		int		false	"只统计区块高度大于等于它的记录"
//	@Param			tx_hash			query		string	false	"交易 hash，精确匹配"
//	@Success		200				{object}	stream.CommonResp{data=handler.MaxIDResp}	"code=200 成功；业务失败也是 HTTP 200，code=500，message 为原因"
//	@Failure		401	{object}	stream.CommonResp	"不在 IP 白名单且未带有效 API Key"
//	@Security		ApiKeyAuth
//	@Security		BearerAuth
//	@Router			/v1/mos/max/id [get]
func (m *Mos) MaxID(c *gin.Context) {
	var req stream.MosListReq
	if err := c.ShouldBind(&req); err != nil {
		WriteResponse(c, err, nil)
		return
	}
	if req.ProjectId == 0 {
		WriteResponse(c, errors.New("param project id is zero"), nil)
		return
	}

	ret, err := m.srv.MaxID(c, &req)
	if err != nil {
		WriteResponse(c, errors.Wrap(err, "get Mos max id failed"), nil)
		return
	}
	WriteResponse(c, nil, ret)
}

// BlockList 拉取某个区块里已匹配的事件日志
//
//	@Summary		按区块拉取事件日志
//	@Description	返回 chain_id 链上、恰好在 block_number 这个区块里的记录（精确匹配，不是范围），不保证顺序，也没有游标，单个区块超过 limit 条时取不全。
//	@Description	注意：返回体里的 total 恒为 0，list 里的 block_hash 为空
//	@Tags			mos
//	@Produce		json
//	@Param			chain_id		query		int		true	"链 id，必填且非 0"
//	@Param			block_number	query		int		true	"区块高度，精确匹配；不传等于查 0 号区块，结果为空"
//	@Param			topic			query		string	true	"事件 topic，多个用英文逗号分隔，必填：不传时只会用 event 表 id 最小的 100 个事件去匹配，结果不完整且不会报错"
//	@Param			project_id		query		int		false	"项目 id；不传则不限项目"
//	@Param			limit			query		int		false	"条数，1~100；不传、0 或大于 100 时按 10"
//	@Success		200				{object}	stream.CommonResp{data=stream.MosListResp}	"code=200 成功；业务失败也是 HTTP 200，code=500，message 为原因"
//	@Failure		401	{object}	stream.CommonResp	"不在 IP 白名单且未带有效 API Key"
//	@Security		ApiKeyAuth
//	@Security		BearerAuth
//	@Router			/v1/mos/block/list [get]
func (m *Mos) BlockList(c *gin.Context) {
	var req stream.MosListReq
	if err := c.ShouldBind(&req); err != nil {
		WriteResponse(c, err, nil)
		return
	}
	if req.ChainId == 0 {
		WriteResponse(c, errors.New("param chain id is zero"), nil)
		return
	}

	ret, err := m.srv.BlockList(c, &req)
	if err != nil {
		WriteResponse(c, errors.Wrap(err, "get Mos list failed"), nil)
		return
	}
	WriteResponse(c, nil, ret)
}
