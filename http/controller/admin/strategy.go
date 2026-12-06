package admin

import (
	"encoding/json"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/model"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

type Strategy struct {
}

type strategyForm struct {
	RowId         uint            `json:"row_id"`
	Name          string          `json:"name"`
	Remark        string          `json:"remark"`
	ConfigOptions json.RawMessage `json:"config_options"`
	IsDefault     *int            `json:"is_default"`
	Enabled       *int            `json:"enabled"`
	Priority      int             `json:"priority"`
}

func (f *strategyForm) toModel() *model.Strategy {
	opts := "{}"
	if len(f.ConfigOptions) > 0 {
		m := map[string]interface{}{}
		// 允许传对象，也允许传 JSON 字符串
		if json.Unmarshal(f.ConfigOptions, &m) == nil {
			if b, err := json.Marshal(m); err == nil {
				opts = string(b)
			}
		} else {
			var s string
			if json.Unmarshal(f.ConfigOptions, &s) == nil && s != "" {
				opts = s
			}
		}
	}
	enabled := 1
	if f.Enabled != nil {
		enabled = *f.Enabled
	}
	isDefault := 0
	if f.IsDefault != nil {
		isDefault = *f.IsDefault
	}
	return &model.Strategy{
		RowId:         f.RowId,
		Name:          f.Name,
		Remark:        f.Remark,
		ConfigOptions: opts,
		IsDefault:     isDefault,
		Enabled:       enabled,
		Priority:      f.Priority,
	}
}

// List 策略列表
// @Tags 策略
// @Summary 策略列表
// @Router /admin/strategy/list [get]
// @Security token
func (ct *Strategy) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	res := service.AllService.StrategyService.List(uint(page), uint(pageSize))
	response.Success(c, res)
}

// Detail 策略详情
// @Tags 策略
// @Summary 策略详情
// @Router /admin/strategy/detail/{id} [get]
// @Security token
func (ct *Strategy) Detail(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	st := service.AllService.StrategyService.Info(uint(id))
	if st.RowId == 0 {
		response.Fail(c, 101, response.TranslateMsg(c, "ItemNotFound"))
		return
	}
	response.Success(c, st)
}

// Create 创建策略
// @Tags 策略
// @Summary 创建策略
// @Router /admin/strategy/create [post]
// @Security token
func (ct *Strategy) Create(c *gin.Context) {
	f := &strategyForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	if f.Name == "" {
		response.Fail(c, 101, "name required")
		return
	}
	st := f.toModel()
	if err := service.AllService.StrategyService.Create(st); err != nil {
		response.Fail(c, 101, err.Error())
		return
	}
	response.Success(c, st)
}

// Update 更新策略
// @Tags 策略
// @Summary 更新策略
// @Router /admin/strategy/update [post]
// @Security token
func (ct *Strategy) Update(c *gin.Context) {
	f := &strategyForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	if f.RowId == 0 {
		response.Fail(c, 101, "row_id required")
		return
	}
	old := service.AllService.StrategyService.Info(f.RowId)
	if old == nil {
		response.Fail(c, 101, "strategy not found")
		return
	}
	st := f.toModel()
	// 局部更新：未传字段沿用原值，避免把策略清空
	if f.Name == "" {
		st.Name = old.Name
	}
	if f.Remark == "" {
		st.Remark = old.Remark
	}
	if len(f.ConfigOptions) == 0 {
		st.ConfigOptions = old.ConfigOptions
	}
	if f.IsDefault == nil {
		st.IsDefault = old.IsDefault
	}
	if f.Enabled == nil {
		st.Enabled = old.Enabled
	}
	if f.Priority == 0 {
		st.Priority = old.Priority
	}
	if err := service.AllService.StrategyService.Update(st); err != nil {
		response.Fail(c, 101, err.Error())
		return
	}
	response.Success(c, st)
}

// Delete 删除策略
// @Tags 策略
// @Summary 删除策略
// @Router /admin/strategy/delete [post]
// @Security token
func (ct *Strategy) Delete(c *gin.Context) {
	f := &struct {
		RowId uint `json:"row_id"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil || f.RowId == 0 {
		response.Fail(c, 101, "row_id required")
		return
	}
	if err := service.AllService.StrategyService.Delete(f.RowId); err != nil {
		response.Fail(c, 101, err.Error())
		return
	}
	response.Success(c, "")
}

type linkForm struct {
	StrategyId uint   `json:"strategy_id"`
	TargetType string `json:"target_type"`
	TargetIds  []uint `json:"target_ids"`
}

// Link 绑定策略
// @Tags 策略
// @Summary 绑定策略到 user/device_group/peer
// @Router /admin/strategy/link [post]
// @Security token
func (ct *Strategy) Link(c *gin.Context) {
	f := &linkForm{}
	if err := c.ShouldBindJSON(f); err != nil || f.StrategyId == 0 || len(f.TargetIds) == 0 {
		response.Fail(c, 101, "strategy_id and target_ids required")
		return
	}
	for _, tid := range f.TargetIds {
		if err := service.AllService.StrategyService.Link(f.StrategyId, f.TargetType, tid); err != nil {
			response.Fail(c, 101, err.Error())
			return
		}
	}
	response.Success(c, "")
}

// Unlink 解除绑定
// @Tags 策略
// @Summary 解除策略绑定
// @Router /admin/strategy/unlink [post]
// @Security token
func (ct *Strategy) Unlink(c *gin.Context) {
	f := &linkForm{}
	if err := c.ShouldBindJSON(f); err != nil || f.StrategyId == 0 {
		response.Fail(c, 101, "strategy_id required")
		return
	}
	for _, tid := range f.TargetIds {
		if err := service.AllService.StrategyService.Unlink(f.StrategyId, f.TargetType, tid); err != nil {
			response.Fail(c, 101, err.Error())
			return
		}
	}
	response.Success(c, "")
}

// Preview 预览某设备最终下发内容
// @Tags 策略
// @Summary 预览设备生效策略
// @Router /admin/strategy/preview/{id} [get]
// @Security token
func (ct *Strategy) Preview(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	peer := service.AllService.PeerService.InfoByRowId(uint(id))
	if peer == nil || peer.RowId == 0 {
		response.Fail(c, 101, response.TranslateMsg(c, "ItemNotFound"))
		return
	}
	opts := service.AllService.StrategyService.ResolveForPeer(peer)
	response.Success(c, gin.H{
		"peer_id":        peer.Id,
		"policy_version": service.AllService.StrategyService.PolicyVersion(),
		"mode":           service.AllService.StrategyService.Mode(),
		"config_options": opts,
	})
}

// Config 读取全局开关
// @Tags 策略
// @Summary 策略全局配置
// @Router /admin/strategy/config [get]
// @Security token
func (ct *Strategy) Config(c *gin.Context) {
	response.Success(c, gin.H{
		"mode":           service.AllService.StrategyService.Mode(),
		"policy_version": service.AllService.StrategyService.PolicyVersion(),
	})
}

// SetConfig 设置全局开关
// @Tags 策略
// @Summary 设置策略全局配置
// @Router /admin/strategy/setConfig [post]
// @Security token
func (ct *Strategy) SetConfig(c *gin.Context) {
	f := &struct {
		Mode string `json:"mode"`
	}{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	service.AllService.StrategyService.SetMode(f.Mode)
	service.AllService.StrategyService.BumpVersion()
	response.Success(c, gin.H{"mode": service.AllService.StrategyService.Mode()})
}

type accessRuleForm struct {
	TargetPeerId uint     `json:"target_peer_id"`
	AllowAll     int      `json:"allow_all"`
	AllowUserIds []uint   `json:"allow_user_ids"`
	AllowPeerIds []string `json:"allow_peer_ids"`
}

// Rule 读取设备访问规则
// @Tags 访问控制
// @Summary 设备访问规则
// @Router /admin/access/rule/{id} [get]
// @Security token
func (ct *Strategy) Rule(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	rule := &model.AccessRule{}
	if service.DB.Where("target_peer_id = ?", id).First(rule).Error != nil {
		response.Success(c, gin.H{"target_peer_id": id, "allow_all": 0, "allow_user_ids": []uint{}, "allow_peer_ids": []string{}})
		return
	}
	response.Success(c, rule)
}

// SaveRule 保存设备访问规则
// @Tags 访问控制
// @Summary 保存设备访问规则
// @Router /admin/access/save [post]
// @Security token
func (ct *Strategy) SaveRule(c *gin.Context) {
	f := &accessRuleForm{}
	if err := c.ShouldBindJSON(f); err != nil || f.TargetPeerId == 0 {
		response.Fail(c, 101, "target_peer_id required")
		return
	}
	uidJson, _ := json.Marshal(f.AllowUserIds)
	pidJson, _ := json.Marshal(f.AllowPeerIds)
	rule := &model.AccessRule{
		TargetPeerId: f.TargetPeerId,
		AllowAll:     f.AllowAll,
		AllowUserIds: string(uidJson),
		AllowPeerIds: string(pidJson),
	}
	if err := service.AllService.StrategyService.SaveAccessRule(rule); err != nil {
		response.Fail(c, 101, err.Error())
		return
	}
	response.Success(c, rule)
}

// Alarms 告警列表
// @Tags 访问控制
// @Summary 白名单拦截/暴力破解等告警
// @Router /admin/access/alarms [get]
// @Security token
func (ct *Strategy) Alarms(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	kind := c.DefaultQuery("kind", "")
	res := &model.AuditAlarmList{}
	q := service.DB.Model(&model.AuditAlarm{})
	if kind != "" {
		q = q.Where("kind = ?", kind)
	}
	var total int64
	q.Count(&total)
	q.Scopes(service.Paginate(uint(page), uint(pageSize))).Order("row_id desc").Find(&res.Alarms)
	res.Page = int64(page)
	res.PageSize = int64(pageSize)
	res.Total = total
	response.Success(c, res)
}
