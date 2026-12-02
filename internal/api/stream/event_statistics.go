package stream

type EventStatisticsResp struct {
	Timezone  string                 `json:"timezone"`   // 统计使用的时区，api.json 的 event_statistics_timezone，默认 UTC
	StartDate string                 `json:"start_date"` // 第一天，YYYY-MM-DD
	EndDate   string                 `json:"end_date"`   // 最后一天（今天），YYYY-MM-DD
	UpdatedAt int64                  `json:"updated_at"` // 统计数据最后更新时间，Unix 秒
	Days      []DailyEventStatistics `json:"days"`       // 按天的统计
}

type DailyEventStatistics struct {
	Date      string                 `json:"date"`       // 日期，YYYY-MM-DD
	UpdatedAt int64                  `json:"updated_at"` // 该天数据最后更新时间，Unix 秒
	Chains    []ChainEventStatistics `json:"chains"`     // 各链计数
}

type ChainEventStatistics struct {
	ChainId    string `json:"chain_id"`    // 链 id
	MessageOut int64  `json:"message_out"` // 当天 MessageOut 事件数
	MessageIn  int64  `json:"message_in"`  // 当天 MessageIn 事件数
}
