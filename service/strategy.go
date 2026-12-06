package service

import (
	"encoding/json"
	"errors"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lejianwen/rustdesk-api/v2/model"
)

type StrategyService struct {
}

// corePolicyKeys 核心受管子集：服务端全量声明，不在策略里即下发空串（客户端会删除该键，回落内置默认）
var corePolicyKeys = []string{
	"access-mode",
	"enable-keyboard", "enable-clipboard", "enable-file-transfer", "enable-audio",
	"enable-terminal", "enable-tunnel", "enable-camera", "enable-remote-printer",
	"enable-remote-restart", "enable-record-session", "enable-block-input",
	"enable-privacy-mode", "enable-lan-discovery",
	"approve-mode", "verification-method", "temporary-password-length",
	"allow-remote-config-modification", "allow-only-conn-window-open",
	"allow-auto-disconnect", "auto-disconnect-timeout", "allow-remove-wallpaper",
	"allow-scope-violation-close", "allow-scope-violation-alarm",
	"whitelist", "id-whitelist",
}

// allowedPolicyKeys 允许下发的键白名单（含扩展键）。凡不在此表内的键一律丢弃，防止误配到客户端黑名单项
var allowedPolicyKeys = map[string]bool{
	"access-mode": true, "enable-keyboard": true, "enable-remote-printer": true,
	"enable-clipboard": true, "enable-file-transfer": true, "enable-audio": true,
	"enable-terminal": true, "enable-tunnel": true, "enable-remote-restart": true,
	"enable-record-session": true, "enable-block-input": true, "enable-privacy-mode": true,
	"enable-camera": true, "allow-remote-config-modification": true,
	"approve-mode": true, "verification-method": true, "temporary-password-length": true,
	"allow-numeric-one-time-password": true, "allow-hide-cm": true,
	"enable-lan-discovery": true, "direct-server": true, "direct-access-port": true,
	"whitelist": true, "id-whitelist": true,
	"allow-auto-disconnect": true, "auto-disconnect-timeout": true, "allow-remove-wallpaper": true,
	"allow-only-conn-window-open": true, "allow-scope-violation-close": true,
	"allow-scope-violation-alarm": true,
	"disable-udp":                 true,
	"hide-recording-button":       true,
	"allow-auto-record-incoming":  true, "allow-auto-record-outgoing": true,
}

const (
	SysKeyPolicyVersion = "policy_version"
	SysKeyStrategyMode  = "strategy_mode"
)

var strategyTablesOnce sync.Once

// EnsureTables 首次使用时自动建表，避免改动启动迁移入口；
// 幂等，进程内只执行一次
func (ss *StrategyService) EnsureTables() {
	strategyTablesOnce.Do(func() {
		err := DB.AutoMigrate(
			&model.Strategy{},
			&model.StrategyLink{},
			&model.AccessRule{},
			&model.SysSetting{},
			&model.AuditAlarm{},
		)
		if err != nil {
			Logger.Errorf("strategy tables migrate failed: %v", err)
		} else {
			Logger.Info("strategy tables ready")
		}
	})
}

func (ss *StrategyService) getSetting(k string) (string, bool) {
	ss.EnsureTables()
	row := &model.SysSetting{}
	if DB.Where("k = ?", k).First(row).Error != nil {
		return "", false
	}
	return row.V, true
}

func (ss *StrategyService) setSetting(k, v string) {
	row := &model.SysSetting{}
	if DB.Where("k = ?", k).First(row).Error != nil {
		DB.Create(&model.SysSetting{K: k, V: v})
		return
	}
	DB.Model(&model.SysSetting{}).Where("k = ?", k).Update("v", v)
}

// Mode enforce=每次心跳都下发（用户本地改动 15s 内被回弹）；lazy=仅策略变更后下发一次
func (ss *StrategyService) Mode() string {
	if v, ok := ss.getSetting(SysKeyStrategyMode); ok && v == "lazy" {
		return "lazy"
	}
	return "enforce"
}

func (ss *StrategyService) SetMode(mode string) {
	if mode != "lazy" {
		mode = "enforce"
	}
	ss.setSetting(SysKeyStrategyMode, mode)
}

// PolicyVersion 当前策略版本（0 表示从未配置过任何策略，此时不下发）
func (ss *StrategyService) PolicyVersion() int64 {
	v, ok := ss.getSetting(SysKeyPolicyVersion)
	if !ok {
		return 0
	}
	n, _ := strconv.ParseInt(v, 10, 64)
	return n
}

// BumpVersion 任何策略/ACL 变更后调用，返回新版本号（单调递增）
func (ss *StrategyService) BumpVersion() int64 {
	now := time.Now().Unix()
	if v, ok := ss.getSetting(SysKeyPolicyVersion); ok {
		if old, err := strconv.ParseInt(v, 10, 64); err == nil && old >= now {
			now = old + 1
		}
	}
	ss.setSetting(SysKeyPolicyVersion, strconv.FormatInt(now, 10))
	return now
}

func (ss *StrategyService) mergeLayer(layer []*model.Strategy, opts map[string]string) {
	for _, st := range layer {
		if st == nil || st.ConfigOptions == "" {
			continue
		}
		m := map[string]string{}
		if json.Unmarshal([]byte(st.ConfigOptions), &m) != nil {
			Logger.Warnf("strategy %d config_options unmarshal failed", st.RowId)
			continue
		}
		for k, v := range m {
			if !allowedPolicyKeys[k] {
				Logger.Warnf("strategy %d contains disallowed key %s, skipped", st.RowId, k)
				continue
			}
			opts[k] = v
		}
	}
}

func (ss *StrategyService) strategiesFor(targetType string, targetId uint) []*model.Strategy {
	res := []*model.Strategy{}
	if targetId == 0 {
		return res
	}
	ids := []uint{}
	DB.Model(&model.StrategyLink{}).
		Where("target_type = ? AND target_id = ?", targetType, targetId).
		Pluck("strategy_id", &ids)
	if len(ids) == 0 {
		return res
	}
	DB.Where("row_id IN ? AND enabled = 1", ids).Order("priority asc, row_id asc").Find(&res)
	return res
}

// ResolveForPeer 求某台设备最终生效的策略集合
func (ss *StrategyService) ResolveForPeer(peer *model.Peer) map[string]string {
	ss.EnsureTables()
	opts := make(map[string]string, len(corePolicyKeys))
	for _, k := range corePolicyKeys {
		opts[k] = ""
	}
	defs := []*model.Strategy{}
	DB.Where("is_default = 1 AND enabled = 1").Order("priority asc, row_id asc").Find(&defs)

	ss.mergeLayer(defs, opts)                                           // 全局默认
	ss.mergeLayer(ss.strategiesFor("user", peer.UserId), opts)          // 账号
	ss.mergeLayer(ss.strategiesFor("device_group", peer.GroupId), opts) // 设备分组
	ss.mergeLayer(ss.strategiesFor("peer", peer.RowId), opts)           // 单设备

	if wl, ok := ss.BuildIdWhitelist(peer); ok {
		opts["id-whitelist"] = wl // ACL 托管，覆盖策略里手写的值
	}
	return opts
}

// BuildIdWhitelist 依据 access_rules 计算该设备的连接白名单
// ok=false 表示不做限制（不下发该键）
func (ss *StrategyService) BuildIdWhitelist(peer *model.Peer) (string, bool) {
	if peer == nil || peer.RowId == 0 || peer.Id == "" {
		return "", false
	}
	ids := map[string]struct{}{peer.Id: {}}

	rule := &model.AccessRule{}
	hasRule := DB.Where("target_peer_id = ?", peer.RowId).First(rule).Error == nil && rule.RowId > 0
	if hasRule {
		if rule.AllowAll == 1 {
			return "", true
		}
		explicit := []string{}
		_ = json.Unmarshal([]byte(rule.AllowPeerIds), &explicit)
		for _, x := range explicit {
			if x = strings.TrimSpace(x); x != "" {
				ids[x] = struct{}{}
			}
		}
		uids := []uint{}
		_ = json.Unmarshal([]byte(rule.AllowUserIds), &uids)
		if len(uids) > 0 {
			ps := []*model.Peer{}
			DB.Where("user_id IN ?", uids).Find(&ps)
			for _, p := range ps {
				if p.Id != "" {
					ids[p.Id] = struct{}{}
				}
			}
		}
	} else {
		// 零配置默认：同账号设备互连，保持升级前后行为一致
		if peer.UserId == 0 {
			return "", false
		}
		ps := []*model.Peer{}
		DB.Where("user_id = ?", peer.UserId).Find(&ps)
		for _, p := range ps {
			if p.Id != "" {
				ids[p.Id] = struct{}{}
			}
		}
	}

	if len(ids) > 200 {
		Logger.Warnf("id-whitelist of peer %s exceeds 200 (%d), skipped", peer.Id, len(ids))
		return "", false
	}
	list := make([]string, 0, len(ids))
	for k := range ids {
		list = append(list, k)
	}
	sort.Strings(list)
	return strings.Join(list, ","), true
}

// Create 新建策略并推进版本号
func (ss *StrategyService) Create(st *model.Strategy) error {
	ss.EnsureTables()
	if st.ConfigOptions == "" {
		st.ConfigOptions = "{}"
	}
	if err := DB.Create(st).Error; err != nil {
		return err
	}
	ss.BumpVersion()
	return nil
}

// Update 更新策略并推进版本号
func (ss *StrategyService) Update(st *model.Strategy) error {
	ss.EnsureTables()
	if err := DB.Model(&model.Strategy{}).Where("row_id = ?", st.RowId).Updates(map[string]interface{}{
		"name":           st.Name,
		"remark":         st.Remark,
		"config_options": st.ConfigOptions,
		"is_default":     st.IsDefault,
		"enabled":        st.Enabled,
		"priority":       st.Priority,
	}).Error; err != nil {
		return err
	}
	ss.BumpVersion()
	return nil
}

// Delete 删除策略（含绑定关系）并推进版本号
func (ss *StrategyService) Delete(rowId uint) error {
	ss.EnsureTables()
	if err := DB.Where("row_id = ?", rowId).Delete(&model.Strategy{}).Error; err != nil {
		return err
	}
	DB.Where("strategy_id = ?", rowId).Delete(&model.StrategyLink{})
	ss.BumpVersion()
	return nil
}

// Link 绑定策略到 user/device_group/peer
func (ss *StrategyService) Link(strategyId uint, targetType string, targetId uint) error {
	ss.EnsureTables()
	if targetType != "user" && targetType != "device_group" && targetType != "peer" {
		return errors.New("invalid target_type")
	}
	link := &model.StrategyLink{}
	if DB.Where("strategy_id = ? AND target_type = ? AND target_id = ?",
		strategyId, targetType, targetId).First(link).Error == nil && link.RowId > 0 {
		return nil
	}
	if err := DB.Create(&model.StrategyLink{
		StrategyId: strategyId, TargetType: targetType, TargetId: targetId,
	}).Error; err != nil {
		return err
	}
	ss.BumpVersion()
	return nil
}

// Unlink 解除绑定
func (ss *StrategyService) Unlink(strategyId uint, targetType string, targetId uint) error {
	ss.EnsureTables()
	if err := DB.Where("strategy_id = ? AND target_type = ? AND target_id = ?",
		strategyId, targetType, targetId).Delete(&model.StrategyLink{}).Error; err != nil {
		return err
	}
	ss.BumpVersion()
	return nil
}

// List 策略列表
func (ss *StrategyService) List(page, pageSize uint) *model.StrategyList {
	ss.EnsureTables()
	res := &model.StrategyList{}
	var total int64
	DB.Model(&model.Strategy{}).Count(&total)
	DB.Scopes(Paginate(page, pageSize)).Order("row_id asc").Find(&res.Strategies)
	res.Page = int64(page)
	res.PageSize = int64(pageSize)
	res.Total = total
	return res
}

// Info 单条策略
func (ss *StrategyService) Info(rowId uint) *model.Strategy {
	ss.EnsureTables()
	st := &model.Strategy{}
	DB.Where("row_id = ?", rowId).First(st)
	return st
}

// SaveAccessRule 保存设备访问规则并推进版本号
func (ss *StrategyService) SaveAccessRule(rule *model.AccessRule) error {
	ss.EnsureTables()
	ex := &model.AccessRule{}
	if DB.Where("target_peer_id = ?", rule.TargetPeerId).First(ex).Error == nil && ex.RowId > 0 {
		rule.RowId = ex.RowId
		if err := DB.Model(&model.AccessRule{}).Where("row_id = ?", ex.RowId).Updates(map[string]interface{}{
			"allow_all":      rule.AllowAll,
			"allow_user_ids": rule.AllowUserIds,
			"allow_peer_ids": rule.AllowPeerIds,
		}).Error; err != nil {
			return err
		}
	} else if err := DB.Create(rule).Error; err != nil {
		return err
	}
	ss.BumpVersion()
	return nil
}
