package api

import (
	"encoding/json"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	request "github.com/lejianwen/rustdesk-api/v2/http/request/api"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/model"
	"github.com/lejianwen/rustdesk-api/v2/service"
	"time"
)

type Audit struct {
}

// AuditConn
// @Tags 审计
// @Summary 审计连接
// @Description 审计连接
// @Accept  json
// @Produce  json
// @Param body body request.AuditConnForm true "审计连接"
// @Success 200 {string} string ""
// @Failure 500 {object} response.Response
// @Router /audit/conn [post]
func (a *Audit) AuditConn(c *gin.Context) {
	af := &request.AuditConnForm{}
	err := c.ShouldBindBodyWith(af, binding.JSON)
	if err != nil {
		response.Error(c, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	/*ttt := &gin.H{}
	c.ShouldBindBodyWith(ttt, binding.JSON)
	fmt.Println(ttt)*/
	ac := af.ToAuditConn()
	if af.Action == model.AuditActionNew {
		service.AllService.AuditService.CreateAuditConn(ac)
	} else if af.Action == model.AuditActionClose {
		ex := service.AllService.AuditService.InfoByPeerIdAndConnId(af.Id, af.ConnId)
		if ex.Id != 0 {
			ex.CloseTime = time.Now().Unix()
			service.AllService.AuditService.UpdateAuditConn(ex)
		}
	} else if af.Action == "" {
		ex := service.AllService.AuditService.InfoByPeerIdAndConnId(af.Id, af.ConnId)
		if ex.Id != 0 {
			up := &model.AuditConn{
				IdModel:   model.IdModel{Id: ex.Id},
				FromPeer:  ac.FromPeer,
				FromName:  ac.FromName,
				SessionId: ac.SessionId,
				Type:      ac.Type,
			}
			service.AllService.AuditService.UpdateAuditConn(up)
		}
	}
	response.Success(c, "")
}

// AuditFile
// @Tags 审计
// @Summary 审计文件
// @Description 审计文件
// @Accept  json
// @Produce  json
// @Param body body request.AuditFileForm true "审计文件"
// @Success 200 {string} string ""
// @Failure 500 {object} response.Response
// @Router /audit/file [post]
func (a *Audit) AuditFile(c *gin.Context) {
	aff := &request.AuditFileForm{}
	err := c.ShouldBindBodyWith(aff, binding.JSON)
	if err != nil {
		response.Error(c, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	//ttt := &gin.H{}
	//c.ShouldBindBodyWith(ttt, binding.JSON)
	//fmt.Println(ttt)
	af := aff.ToAuditFile()
	service.AllService.AuditService.CreateAuditFile(af)
	response.Success(c, "")
}

// 客户端告警类型（对应客户端 AlarmAuditType 枚举值）
var alarmKindNames = map[int]string{
	0:  "ip_whitelist",
	1:  "exceed_30_attempts",
	2:  "six_attempts_1min",
	6:  "ipv6_prefix_attempts",
	7:  "terminal_login_backoff",
	8:  "terminal_login_concurrency",
	9:  "session_scope_violation",
	10: "id_whitelist",
}

type auditAlarmForm struct {
	Id     string `json:"id"`
	Uuid   string `json:"uuid"`
	Typ    int    `json:"typ"`
	Info   string `json:"info"`
	ConnId int    `json:"conn_id"`
	Nonce  string `json:"nonce"`
}

// AuditAlarm
// @Tags 审计
// @Summary 审计告警
// @Description 客户端白名单拦截/暴力破解/越权等告警上报
// @Accept  json
// @Produce  json
// @Success 200 {string} string ""
// @Failure 500 {object} response.Response
// @Router /audit/alarm [post]
func (a *Audit) AuditAlarm(c *gin.Context) {
	af := &auditAlarmForm{}
	if err := c.ShouldBindBodyWith(af, binding.JSON); err != nil || af.Id == "" {
		c.JSON(200, gin.H{})
		return
	}
	info := map[string]interface{}{}
	_ = json.Unmarshal([]byte(af.Info), &info)
	str := func(k string) string {
		if v, ok := info[k].(string); ok {
			return v
		}
		return ""
	}
	alarm := &model.AuditAlarm{
		PeerId:   af.Id,
		Kind:     af.Typ,
		KindName: alarmKindNames[af.Typ],
		SrcId:    str("id"),
		SrcIp:    str("ip"),
		SrcName:  str("name"),
		Detail:   af.Info,
	}
	service.AllService.StrategyService.EnsureTables()
	service.DB.Create(alarm)
	c.JSON(200, gin.H{})
}
