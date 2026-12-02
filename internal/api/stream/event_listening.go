package stream

type ListeningEvent struct {
	Id          int64  `json:"id"`           // 事件 id
	ProjectId   int64  `json:"project_id"`   // 项目 id
	Address     string `json:"address"`      // 合约地址
	Format      string `json:"format"`       // 事件签名
	Topic       string `json:"topic"`        // 事件 topic
	BlockNumber string `json:"block_number"` // 注册时指定的起始高度，latest 或十进制字符串
	Created     int64  `json:"created"`      // 创建时间，Unix 秒
}

type ListeningEventsResp struct {
	ChainId string            `json:"chain_id"` // 查询的链 id
	Total   int64             `json:"total"`    // list 条数
	List    []*ListeningEvent `json:"list"`     // 该链生效的事件定义，含不限链的全局定义，按 id 升序
}
