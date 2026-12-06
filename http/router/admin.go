package router

import (
	"github.com/gin-gonic/gin"
	_ "github.com/lejianwen/rustdesk-api/v2/docs/admin"
	"github.com/lejianwen/rustdesk-api/v2/global"
	"github.com/lejianwen/rustdesk-api/v2/http/controller/admin"
	"github.com/lejianwen/rustdesk-api/v2/http/middleware"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"net/http"
)

func AdminInit(g *gin.Engine) {
	if global.Config.App.ShowSwagger == 1 {
		g.GET("/admin/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.InstanceName("admin")))
	}

	// 加载 HTML 模板
	g.LoadHTMLGlob("resources/templates/*")
	ag := g.Group("/api/admin")
	{
		l := &admin.Login{}
		tag := tagGroup(ag, "")
		{
			tag.GET("/login-options", l.LoginOptions)
			tag.POST("/login", l.Login)
		}
	}

	ag.Use(middleware.AdminAuth())
	{
		l := &admin.Login{}
		tag := tagGroup(ag, "")
		{
			tag.POST("/logout", l.Logout)
			tag.GET("/currentUser", l.CurrentUser)
		}
	}
	// 公共
	{
		c := &admin.Common{}
		tag := tagGroup(ag, "")
		{
			tag.POST("/upload", c.Upload)
			tag.GET("/config", c.Config)
		}
	}
	{
		u := &admin.User{}
		tag := tagGroup(ag, "/user")
		{
			tag.GET("/current", u.Current)
			tag.GET("/list", u.List)
			tag.GET("/detail/:id", u.Detail)
			tag.POST("/create", u.Create)
			tag.POST("/update", u.Update)
			tag.POST("/delete", u.Delete)
			tag.POST("/updatePassword", u.UpdatePassword)
			tag.POST("/changeCurPassword", u.ChangeCurPassword)
			tag.POST("/batchDelete", u.BatchDelete)
			tag.POST("/updateStatus", u.UpdateStatus)
		}
	}
	{
		g := &admin.Group{}
		tag := tagGroup(ag, "/group")
		{
			tag.GET("/list", g.List)
			tag.GET("/detail/:id", g.Detail)
			tag.POST("/create", g.Create)
			tag.POST("/update", g.Update)
			tag.POST("/delete", g.Delete)
			tag.POST("/batchDelete", g.BatchDelete)
		}
	}
	{
		p := &admin.Peer{}
		tag := tagGroup(ag, "/peer")
		{
			tag.GET("/list", p.List)
			tag.GET("/detail/:id", p.Detail)
			tag.POST("/update", p.Update)
			tag.POST("/delete", p.Delete)
			tag.POST("/batchDelete", p.BatchDelete)
		}
	}
	{
		ab := &admin.AddressBook{}
		tag := tagGroup(ag, "/addressBook")
		{
			tag.GET("/list", ab.List)
			tag.GET("/detail/:id", ab.Detail)
			tag.POST("/create", ab.Create)
			tag.POST("/update", ab.Update)
			tag.POST("/delete", ab.Delete)
			tag.POST("/batchDelete", ab.BatchDelete)
		}
	}
	{
		t := &admin.Tag{}
		tag := tagGroup(ag, "/tag")
		{
			tag.GET("/list", t.List)
			tag.POST("/create", t.Create)
			tag.POST("/delete", t.Delete)
			tag.POST("/rename", t.Rename)
			tag.POST("/updateColor", t.UpdateColor)
			tag.POST("/batchDelete", t.BatchDelete)
		}
	}
	{
		a := &admin.Audit{}
		tag := tagGroup(ag, "/audit")
		{
			tag.GET("/conn/list", a.ConnList)
			tag.GET("/conn/detail/:id", a.ConnDetail)
			tag.GET("/file/list", a.FileList)
			tag.GET("/file/detail/:id", a.FileDetail)
		}
	}
	{
		ll := &admin.LoginLog{}
		tag := tagGroup(ag, "/loginLog")
		{
			tag.GET("/list", ll.List)
			tag.GET("/detail/:id", ll.Detail)
		}
	}
	{
		sh := &admin.ShareRecord{}
		tag := tagGroup(ag, "/shareRecord")
		{
			tag.GET("/list", sh.List)
			tag.GET("/detail/:id", sh.Detail)
			tag.POST("/delete", sh.Delete)
			tag.POST("/batchDelete", sh.BatchDelete)
		}
	}

	// 策略同步与访问控制
	{
		s := &admin.Strategy{}
		tag := tagGroup(ag, "/strategy")
		{
			tag.GET("/list", s.List)
			tag.GET("/detail/:id", s.Detail)
			tag.POST("/create", s.Create)
			tag.POST("/update", s.Update)
			tag.POST("/delete", s.Delete)
			tag.POST("/link", s.Link)
			tag.POST("/unlink", s.Unlink)
			tag.GET("/preview/:id", s.Preview)
			tag.GET("/config", s.Config)
			tag.POST("/setConfig", s.SetConfig)
		}
	}
	{
		s := &admin.Strategy{}
		tag := tagGroup(ag, "/access")
		{
			tag.GET("/rule/:id", s.Rule)
			tag.POST("/save", s.SaveRule)
			tag.GET("/alarms", s.Alarms)
		}
	}

	//访问静态文件
	g.StaticFS("/upload", http.Dir(global.Config.Gin.ResourcesPath+"/public/upload"))
}

func tagGroup(g *gin.RouterGroup, path string) *gin.RouterGroup {
	if path == "" {
		return g
	}
	return g.Group(path)
}
