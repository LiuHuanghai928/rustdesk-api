package model

// Strategy 策略模板：一组可下发给客户端 config_options 的键值
type Strategy struct {
	RowId         uint   `json:"row_id" gorm:"primaryKey;"`
	Name          string `json:"name" gorm:"default:'';not null;index"`
	Remark        string `json:"remark" gorm:"default:'';not null;"`
	ConfigOptions string `json:"config_options" gorm:"type:text;default:'{}';not null"`
	IsDefault     int    `json:"is_default" gorm:"default:0;not null"`
	Enabled       int    `json:"enabled" gorm:"default:1;not null"`
	Priority      int    `json:"priority" gorm:"default:0;not null"`
	TimeModel
}

// StrategyLink 策略与 user/device_group/peer 的绑定关系
type StrategyLink struct {
	RowId      uint   `json:"row_id" gorm:"primaryKey;"`
	StrategyId uint   `json:"strategy_id" gorm:"default:0;not null;index"`
	TargetType string `json:"target_type" gorm:"default:'';not null;index"`
	TargetId   uint   `json:"target_id" gorm:"default:0;not null;index"`
	TimeModel
}

// AccessRule 设备级访问控制：谁可以连接这台被控设备
type AccessRule struct {
	RowId        uint   `json:"row_id" gorm:"primaryKey;"`
	TargetPeerId uint   `json:"target_peer_id" gorm:"default:0;not null;uniqueIndex"`
	AllowAll     int    `json:"allow_all" gorm:"default:0;not null"`
	AllowUserIds string `json:"allow_user_ids" gorm:"type:text;default:'[]';not null"`
	AllowPeerIds string `json:"allow_peer_ids" gorm:"type:text;default:'[]';not null"`
	TimeModel
}

// SysSetting 键值配置（policy_version / strategy_mode）
type SysSetting struct {
	K string `json:"k" gorm:"primaryKey;size:64"`
	V string `json:"v" gorm:"type:text;default:'';not null"`
}

// AuditAlarm 客户端告警审计（白名单拦截/暴力破解/越权等）
type AuditAlarm struct {
	RowId    uint   `json:"row_id" gorm:"primaryKey;"`
	PeerId   string `json:"peer_id" gorm:"default:'';not null;index"`
	Kind     int    `json:"kind" gorm:"default:0;not null;index"`
	KindName string `json:"kind_name" gorm:"default:'';not null"`
	SrcId    string `json:"src_id" gorm:"default:'';not null"`
	SrcIp    string `json:"src_ip" gorm:"default:'';not null"`
	SrcName  string `json:"src_name" gorm:"default:'';not null"`
	Detail   string `json:"detail" gorm:"type:text;default:'';not null"`
	TimeModel
}

// StrategyList 策略列表
type StrategyList struct {
	Strategies []*Strategy `json:"list"`
	Pagination
}

// AuditAlarmList 告警列表
type AuditAlarmList struct {
	Alarms []*AuditAlarm `json:"list"`
	Pagination
}
