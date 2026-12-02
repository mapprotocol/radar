package stream

type CommonResp struct {
	Code    int         `json:"code"`    // 200 成功；500 业务失败（HTTP 状态码仍是 200）；400/401/503 见各接口
	Message string      `json:"message"` // success 或失败原因
	Data    interface{} `json:"data"`    // 业务数据，失败时为 null
}

type GetProjectResp struct {
	Id      int64  `json:"id"`      // 项目 id
	Name    string `json:"name"`    // 项目名
	Desc    string `json:"desc"`    // 项目描述
	Created int64  `json:"created"` // 创建时间，Unix 秒
}

type AddEventResp struct {
	ProjectId   int64  `json:"project_id"`
	Format      string `json:"format"`
	BlockNumber string `json:"block_number"`
}

type GetEventResp struct {
	Id        int64  `json:"id"`         // 事件 id
	ProjectId int64  `json:"project_id"` // 项目 id
	Format    string `json:"format"`     // 事件签名
	Topic     string `json:"topic"`      // 事件 topic
	Created   int64  `json:"created"`    // 创建时间，Unix 秒
}

type EventListResp struct {
	Total int64           `json:"total"` // 满足条件的总数（含 id 游标条件，不受 limit 影响）
	Page  int64           `json:"page"`  // 原样回显请求里的 offset，未生效
	Limit int64           `json:"limit"` // 原样回显请求里的 limit
	List  []*GetEventResp `json:"list"`  // 事件列表
}

type GetMosResp struct {
	Id              int64  `json:"id"`               // 记录 id，用作 /v1/mos/list 的游标
	ProjectId       int64  `json:"project_id"`       // 项目 id
	ChainId         int64  `json:"chain_id"`         // 链 id
	EventId         int64  `json:"event_id"`         // 匹配到的事件 id
	TxHash          string `json:"tx_hash"`          // 交易 hash
	ContractAddress string `json:"contract_address"` // 发出日志的合约地址
	Topic           string `json:"topic"`            // 日志 topic0
	BlockNumber     uint64 `json:"block_number"`     // 区块高度
	BlockHash       string `json:"block_hash"`       // 区块 hash（/v1/mos/block/list 不返回，为空）
	LogIndex        uint   `json:"log_index"`        // 日志在区块内的序号
	LogData         string `json:"log_data"`         // 日志 data，0x 开头的十六进制
	TxIndex         uint   `json:"tx_index"`         // 交易在区块内的序号
	TxTimestamp     uint64 `json:"tx_timestamp"`     // 区块时间，Unix 秒
}

type MosListResp struct {
	Total int64         `json:"total"` // 恒为 0（计数已关闭），翻页以 list 是否为空为准
	List  []*GetMosResp `json:"list"`  // 日志列表
}
