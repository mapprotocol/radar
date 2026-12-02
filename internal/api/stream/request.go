package stream

type AddProjectReq struct {
	Name string `json:"name" validate:"required"` // 项目名，必填
	Desc string `json:"desc"`                     // 项目描述，可选
}

type GetProjectReq struct {
	Id   int64  `json:"id" form:"id"`                         // 项目 id，可选，和 name 同时匹配
	Name string `json:"name" form:"name" validate:"required"` // 项目名，必填
}

type AddEventReq struct {
	ProjectId   int64  `json:"project_id" validate:"required"` // 项目 id，必填且非 0（不校验是否存在）
	ChainId     int64  `json:"chain_id"`                       // 链 id；不传或 0 表示所有链
	Format      string `json:"format" validate:"required"`     // 事件签名，必填，如 MessageOut(bytes32,uint256,bytes)
	Address     string `json:"address" validate:"required"`    // 合约地址，必填，不能是零地址
	BlockNumber string `json:"block_number"`                   // 从哪个高度开始补扫，十进制字符串；不传为 latest，传了必须同时传 chain_id
}

type GetEventReq struct {
	Id        int64  `json:"id" form:"id"`                 // 事件 id，可选
	ProjectId int64  `json:"project_id" form:"project_id"` // 项目 id，可选
	Format    string `json:"format" form:"format"`         // 事件签名，可选
	Topic     string `json:"topic" form:"topic"`           // 事件 topic，可选
}

type DelEventReq struct {
	Id int64 `json:"id" validate:"required"` // 事件 id，必填
}

type EventListReq struct {
	Id        int64  `json:"id" form:"id"`
	ProjectId int64  `json:"project_id" form:"project_id"`
	Format    string `json:"format" form:"format"`
	Topic     string `json:"topic" form:"topic"`
	Offset    int64  `json:"offset" form:"offset"`
	Limit     int64  `json:"limit" form:"limit"`
}

type MosListReq struct {
	Id          int64  `json:"id" form:"id"`
	ProjectId   int64  `json:"project_id" form:"project_id"`
	ChainId     int64  `json:"chain_id" form:"chain_id"`
	Topic       string `json:"topic" form:"topic"`
	Format      string `json:"format" form:"format"`
	TxHash      string `json:"tx_hash" form:"tx_hash"`
	BlockNumber uint64 `json:"block_number" form:"block_number"`
	Limit       int    `json:"limit" form:"limit"`
}

type GetBlockReq struct {
	ChainId int64 `json:"chain_id" form:"chain_id"`
}
