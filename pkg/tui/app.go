package tui

import (
	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
	"github.com/statusmate/statusmatectl/pkg/api"
)

const (
	viewIncidents       = "incidents"
	viewComponents      = "components"
	viewMaintenance     = "maintenance"
	viewTeam            = "team"
	viewServers         = "servers"
	viewTemplates       = "templates"
	viewPublicPages     = "public-pages"
	viewSubscribers     = "subscribers"
	viewRequestLogs     = "request-logs"
	viewMaintDescribe   = "maintDescribe"
	viewIncDescribe     = "incDescribe"
	viewTmplDescribe    = "tmplDescribe"
	viewCompDescribe    = "compDescribe"
	viewPubPageDescribe = "pubPageDescribe"
	viewServerDescribe  = "serverDescribe"
	viewSubDescribe     = "subDescribe"
	viewUpdateDescribe  = "updateDescribe"
	viewSkins           = "skins"
)

// App is the main TUI application.
type App struct {
	tv           *tview.Application
	pages        *Pages
	layout       *tview.Flex
	client       *api.Client
	statusPage   *api.StatusPage
	version      string
	srvInfo      *ServerInfo
	pageSwitcher *PageSwitcher
	navTabs      *NavTabs
	pageActions  *PageActions
	header       *tview.Flex
	current      string
	incidents    *IncidentsView
	components   *ComponentsView
	maintenance  *MaintenanceView
	team         *TeamView
	servers      *ServersView
	templates    *TemplatesView
	publicPages  *PublicPagesView
	subscribers  *SubscribersView
	logs         *RequestLogView
	skins        *SkinsView
	splash       *SplashView
	user         *api.User
	prompt       *CommandPrompt
	breadcrumbs  *BreadcrumbsView
	styles       *Styles
	skinName     string
}

// NewApp creates and initializes the TUI application. skinName selects a skin
// file in ~/.st4/skins/<skinName>.yaml; an empty name uses the built-in theme.
func NewApp(client *api.Client, statusPage *api.StatusPage, version, skinName string) *App {
	a := &App{
		tv:         tview.NewApplication(),
		client:     client,
		statusPage: statusPage,
		version:    version,
	}
	a.loadSkin(skinName)
	a.build()
	return a
}

// loadSkin resolves and installs the active skin. It must run before any view
// is constructed so the global tview Theme is in place. Failures fall back to
// the built-in defaults.
func (a *App) loadSkin(name string) {
	s := resolveSkin(name)
	a.styles = s
	a.skinName = name
	skin = s
	s.apply()
}

// buildViews constructs every view, the layout and the root primitive from the
// active skin. It is called on startup and again by rebuild when the skin
// changes (box-based primitives snapshot their colors at construction, so a new
// skin requires fresh views).
func (a *App) buildViews() {
	a.pages = newPages()

	a.srvInfo = newServerInfo(a)
	a.pageSwitcher = newPageSwitcher(a)
	a.navTabs = newNavTabs(a)
	a.pageActions = newPageActions(a)
	a.breadcrumbs = newBreadcrumbsView(a)

	a.incidents = newIncidentsView(a)
	a.components = newComponentsView(a)
	a.maintenance = newMaintenanceView(a)
	a.team = newTeamView(a)
	a.servers = newServersView(a)
	a.templates = newTemplatesView(a)
	a.publicPages = newPublicPagesView(a)
	a.subscribers = newSubscribersView(a)
	a.logs = newRequestLogView(a)
	a.skins = newSkinsView(a)
	a.splash = newSplashView(a)
	a.prompt = newCommandPrompt(a)

	a.pages.AddPage(viewIncidents, a.incidents.root(), true, true)
	a.pages.AddPage(viewComponents, a.components.root(), true, false)
	a.pages.AddPage(viewMaintenance, a.maintenance.root(), true, false)
	a.pages.AddPage(viewTeam, a.team.root(), true, false)
	a.pages.AddPage(viewServers, a.servers.root(), true, false)
	a.pages.AddPage(viewTemplates, a.templates.root(), true, false)
	a.pages.AddPage(viewPublicPages, a.publicPages.root(), true, false)
	a.pages.AddPage(viewSubscribers, a.subscribers.root(), true, false)
	a.pages.AddPage(viewRequestLogs, a.logs.root(), true, false)
	a.pages.AddPage(viewSkins, a.skins.root(), true, false)

	a.pages.addListener(a.breadcrumbs)

	a.layout = tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(a.buildHeader(), 5, 0, false).
		AddItem(a.prompt, 0, 0, false).
		AddItem(a.pages, 0, 1, true).
		AddItem(a.breadcrumbs, 1, 0, false)

	a.tv.SetRoot(a.layout, true)
	a.tv.SetInputCapture(a.onGlobalKey)
}

func (a *App) build() {
	a.buildViews()
	a.splash.show()

	go func() {
		user, err := a.client.GetMe()
		if err == nil {
			a.user = user
			a.tv.QueueUpdateDraw(a.renderHeader)
		}
	}()

	go func() {
		result, err := a.client.GetPaginatedStatusPages(api.NewAllPaginatedRequest(nil))
		if err != nil || len(result.Results) == 0 {
			return
		}
		a.tv.QueueUpdateDraw(func() {
			a.pageSwitcher.setPages(result.Results)
		})
	}()
}

func (a *App) buildHeader() tview.Primitive {
	a.header = tview.NewFlex()
	a.header.SetDirection(tview.FlexColumn)
	a.header.AddItem(a.srvInfo, clusterInfoWidth, 1, false)
	a.header.AddItem(a.pageSwitcher, pageSwitcherWidth, 1, false)
	a.header.AddItem(a.navTabs, navTabsWidth, 1, false)
	a.header.AddItem(a.pageActions, 0, 1, false)
	return a.header
}

func (a *App) renderHeader() {
	a.srvInfo.render()
	if a.current == viewRequestLogs {
		a.header.ResizeItem(a.pageSwitcher, 0, 0)
		a.header.ResizeItem(a.navTabs, 0, 0)
	} else {
		a.header.ResizeItem(a.pageSwitcher, pageSwitcherWidth, 1)
		a.header.ResizeItem(a.navTabs, navTabsWidth, 1)
		a.pageSwitcher.render()
		a.navTabs.render()
	}
	a.pageActions.render()
}

func (a *App) switchStatusPage(idx int) {
	pages := a.pageSwitcher.pages
	if idx < 0 || idx >= len(pages) {
		return
	}
	a.setCurrentPage(&pages[idx])
}

// setCurrentPage makes p the active status page, records the visit and refreshes.
func (a *App) setCurrentPage(p *api.StatusPage) {
	if p == nil {
		return
	}
	cp := *p // copy: callers may pass a pointer into a slice that is reused on refresh
	a.statusPage = &cp
	a.recordPageVisit(cp.Slug)
	a.renderHeader()

	if a.current != viewPublicPages {
		a.refreshCurrent()
	}
}

// recordPageVisit records slug as the most-recently visited page and persists it
// as the default page.
func (a *App) recordPageVisit(slug string) {
	if a.client == nil || a.client.AuthRC == nil || slug == "" {
		return
	}
	a.client.AuthRC.RecordPageVisit(slug)
	a.client.AuthRC.DefaultStatusPage = slug
	_ = api.SaveAuthRC(a.client.BaseURL, a.client.AuthRC)
}

func (a *App) onGlobalKey(ev *tcell.EventKey) *tcell.EventKey {
	if a.prompt.active {
		return ev
	}

	name, _ := a.pages.GetFrontPage()
	switch name {
	case viewIncidents, viewComponents, viewMaintenance, viewTeam, viewServers, viewTemplates, viewPublicPages, viewSubscribers, viewRequestLogs, viewSkins:
	default:
		return ev
	}

	switch ev.Rune() {
	case ':':
		a.prompt.ActivateCommand()
		return nil
	case '/':
		f, c := a.currentSearch()
		a.prompt.ActivateSearch(f, c)
		return nil
	case 'q':
		a.logs.stopTailing()
		a.tv.Stop()
		return nil
	case 'i':
		a.switchTo(viewIncidents)
		return nil
	case 't':
		a.switchTo(viewTemplates)
		return nil
	case 'c':
		a.switchTo(viewComponents)
		return nil
	case 'm':
		a.switchTo(viewMaintenance)
		return nil
	case 's':
		a.switchTo(viewSubscribers)
		return nil
	case 'r':
		a.refreshCurrent()
		return nil
	}

	if ev = a.pageActions.handleKey(ev); ev == nil {
		return nil
	}

	if r := ev.Rune(); r >= '0' && r <= '9' {
		a.switchStatusPage(int(r - '0'))
		return nil
	}

	return ev
}

func (a *App) currentSearch() (func(string), func()) {
	switch a.current {
	case viewIncidents:
		return a.incidents.filter, a.incidents.clearFilter
	case viewComponents:
		return a.components.filter, a.components.clearFilter
	case viewMaintenance:
		return a.maintenance.filter, a.maintenance.clearFilter
	case viewTeam:
		return a.team.filter, a.team.clearFilter
	case viewServers:
		return a.servers.filter, a.servers.clearFilter
	case viewTemplates:
		return a.templates.filter, a.templates.clearFilter
	case viewPublicPages:
		return a.publicPages.filter, a.publicPages.clearFilter
	case viewSubscribers:
		return a.subscribers.filter, a.subscribers.clearFilter
	case viewRequestLogs:
		return a.logs.filter, a.logs.clearFilter
	case viewSkins:
		return a.skins.filter, a.skins.clearFilter
	}
	return func(string) {}, func() {}
}

func (a *App) switchTo(name string) {
	if a.current == viewRequestLogs && name != viewRequestLogs {
		a.logs.stopTailing()
	}
	a.current = name
	a.pages.Reset(name)
	a.renderHeader()
	a.refreshCurrent()
}

// applySkin persists name as the active skin and re-skins the running session.
func (a *App) applySkin(name string) {
	if name == a.skinName {
		return
	}
	if a.client != nil && a.client.AuthRC != nil {
		a.client.AuthRC.Skin = name
		_ = api.SaveAuthRC(a.client.BaseURL, a.client.AuthRC)
	}
	a.rebuild(name)
}

// rebuild reconstructs all views under the given skin while preserving session
// state (logged-in user, loaded status pages, current view). Required because
// tview primitives snapshot their colors at construction time.
func (a *App) rebuild(name string) {
	a.logs.stopTailing()

	prevUser := a.user
	prevPages := a.pageSwitcher.pages
	prevCurrent := a.current
	if prevCurrent == "" || prevCurrent == viewSkins {
		prevCurrent = viewIncidents
	}

	a.loadSkin(name)
	a.buildViews()

	a.user = prevUser
	if len(prevPages) > 0 {
		a.pageSwitcher.setPages(prevPages)
	}
	a.switchTo(prevCurrent)
	a.tv.SetFocus(a.pages)
}

func (a *App) pushPage(name string) {
	a.pages.Push(name)
}

func (a *App) popPage() {
	a.pages.Pop()
}

func (a *App) refreshCurrent() {
	switch a.current {
	case viewIncidents:
		a.incidents.refresh()
	case viewComponents:
		a.components.refresh()
	case viewMaintenance:
		a.maintenance.refresh()
	case viewTeam:
		a.team.refresh()
	case viewServers:
		a.servers.refresh()
	case viewTemplates:
		a.templates.refresh()
	case viewPublicPages:
		a.publicPages.refresh()
	case viewSubscribers:
		a.subscribers.refresh()
	case viewRequestLogs:
		a.logs.refresh()
	case viewSkins:
		a.skins.refresh()
	}
}

func (a *App) switchServer(domain string) {
	newClient, err := loadServerClient(domain, a.client)
	if err != nil {
		return
	}
	a.client = newClient
	a.user = nil
	a.statusPage = nil
	a.pageSwitcher.pages = nil
	a.renderHeader()
	a.refreshCurrent()

	go func() {
		user, err := a.client.GetMe()
		if err == nil {
			a.user = user
			a.tv.QueueUpdateDraw(a.renderHeader)
		}
	}()

	go func() {
		result, err := a.client.GetPaginatedStatusPages(api.NewAllPaginatedRequest(nil))
		if err != nil || len(result.Results) == 0 {
			return
		}
		a.tv.QueueUpdateDraw(func() {
			a.pageSwitcher.setPages(result.Results)
			if a.statusPage == nil && len(result.Results) > 0 {
				a.statusPage = &result.Results[0]
				a.renderHeader()
				a.refreshCurrent()
			}
		})
	}()
}

func (a *App) dismiss() {
	if a.current == "" {
		a.layout.ResizeItem(a.header, 5, 0)
		a.layout.ResizeItem(a.breadcrumbs, 1, 0)
		a.switchTo(viewIncidents)
	}
}

func (a *App) Quit() {
	a.logs.stopTailing()
	a.tv.Stop()
}

// Run starts the TUI event loop.
func (a *App) Run() error {
	return a.tv.Run()
}
