import { useEffect, useRef, useState, type ReactNode } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { Activity, Archive, CalendarClock, Download, FileText, Globe2, LayoutDashboard, LogOut, Menu, Package, Plus, Server, Settings2, ShieldCheck, Terminal, Users, X } from 'lucide-react'
import { API, APIError, canAdmin, request, setSession, useAPI, type Instance, type Session, type User } from './api'
import { Button, ConfirmProvider, Empty, ErrorNotice, Loading, Notice, PageHeading, Section } from './components'
import { Auth } from './pages/Auth'
import { ArchivedInstances } from './pages/ArchivedInstances'
import { Automation } from './pages/Automation'
import { Backups } from './pages/Backups'
import { Console } from './pages/Console'
import { Dashboard } from './pages/Dashboard'
import { DuplicateInstance } from './pages/DuplicateInstance'
import { Files } from './pages/Files'
import { Jobs } from './pages/Jobs'
import { Mods } from './pages/Mods'
import { NewInstance } from './pages/NewInstance'
import { Overview } from './pages/Overview'
import { Players } from './pages/Players'
import { Settings } from './pages/Settings'
import { Updates } from './pages/Updates'
import { Worlds } from './pages/Worlds'

const sections = [
  { id: 'dashboard', label: 'Dashboard', icon: LayoutDashboard },
  { id: 'console', label: 'Console', icon: Terminal },
  { id: 'files', label: 'Files', icon: FileText },
  { id: 'worlds', label: 'Worlds', icon: Globe2 },
  { id: 'mods', label: 'Mods', icon: Package },
  { id: 'backups', label: 'Backups', icon: Archive },
  { id: 'players', label: 'Players', icon: Users },
  { id: 'automation', label: 'Automation', icon: CalendarClock },
]
export function parseRoute(hash: string) {
  const parts = hash.replace(/^#\/?/, '').split('/').filter(Boolean)
  if (!parts.length) return { page: 'home' }
  if (parts[0] === 'instances' && /^[a-f0-9]{32}$/.test(parts[1] ?? '')) return { page: parts[2] ?? 'dashboard', instanceID: parts[1] }
  if (parts[0] === 'jobs') return { page: 'jobs', jobID: parts[1] }
  if (['archives', 'new', 'settings', 'updates'].includes(parts[0])) return { page: parts[0] }
  return { page: 'not-found' }
}

function ArchivedInstancesRoute({ user }: { user: User }) {
  if (canAdmin(user)) return <ArchivedInstances />
  return <><PageHeading title="Archived instances" /><Empty title="Administrator access is required">Ask the owner to review archived server data.</Empty></>
}

type LeaveGuard = { current: (() => Promise<boolean>) | undefined }

function AppPage({ route, user, instances, instance, leaveGuard }: {
  route: ReturnType<typeof parseRoute>
  user: User
  instances: Instance[]
  instance?: Instance
  leaveGuard: LeaveGuard
}) {
  const noInstancesPage = canAdmin(user)
    ? <NewInstance user={user} />
    : <><PageHeading title="No instances available" /><Empty title="No instance access is assigned">Ask the owner to grant you access to an instance.</Empty></>
  if (route.page === 'home' && instances.length === 0) return noInstancesPage
  const globalPages: Record<string, ReactNode> = {
    home: <Overview user={user} instances={instances} />,
    archives: <ArchivedInstancesRoute user={user} />,
    jobs: <Jobs user={user} instances={instances} id={route.jobID} />,
    updates: <Updates user={user} />,
    settings: <Settings key={instance?.id ?? 'panel'} user={user} instance={instance} instances={instances} />,
    new: noInstancesPage,
  }
  const globalPage = globalPages[route.page]
  if (globalPage !== undefined) return globalPage
  return <InstancePage route={route} user={user} instance={instance} leaveGuard={leaveGuard} />
}

function InstancePage({ route, user, instance, leaveGuard }: {
  route: ReturnType<typeof parseRoute>
  user: User
  instance?: Instance
  leaveGuard: LeaveGuard
}) {
  if (route.instanceID && !instance) return <><PageHeading title="Instance unavailable" /><Empty title="This instance was not returned by the server">It may have been removed, or your account may not have access. Select another instance.</Empty></>
  if (!instance) return <><PageHeading title="Page not found" /><Empty title="This page is not available" action={<a className="button button-primary" href="#/">Go to instances</a>}>Choose a page from the navigation.</Empty></>
  if (route.page === 'duplicate') return <DuplicateInstance instance={instance} user={user} />
  const props = { instance, user }
  switch (route.page) {
    case 'dashboard': return <Dashboard {...props} />
    case 'console': return <Console {...props} />
    case 'files': return <Files {...props} leaveGuard={leaveGuard} />
    case 'worlds': return <Worlds {...props} />
    case 'mods': return <Mods {...props} />
    case 'backups': return <Backups {...props} />
    case 'players': return <Players {...props} />
    case 'automation': return <Automation {...props} />
    default: return <Empty title="Page not found">Choose a page from the navigation.</Empty>
  }
}

function PanelNavigation({ route, user, instance }: {
  route: ReturnType<typeof parseRoute>
  user: User
  instance?: Instance
}) {
  return <>
    <div className="nav-divider" />
    <nav aria-label="Panel pages">
      <a href="#/" className={route.page === 'home' ? 'active' : ''} aria-current={route.page === 'home' ? 'page' : undefined}><LayoutDashboard size={18} />Overview</a>
      {canAdmin(user) && <a href="#/archives" className={route.page === 'archives' ? 'active' : ''} aria-current={route.page === 'archives' ? 'page' : undefined}><Archive size={18} />Archived instances</a>}
      <a href="#/jobs" className={route.page === 'jobs' ? 'active' : ''} aria-current={route.page === 'jobs' ? 'page' : undefined}><Activity size={18} />Jobs</a>
      <a href={instance ? `#/instances/${instance.id}/settings` : '#/settings'} className={route.page === 'settings' ? 'active' : ''} aria-current={route.page === 'settings' ? 'page' : undefined}><Settings2 size={18} />Settings</a>
      <a href="#/updates" className={route.page === 'updates' ? 'active' : ''} aria-current={route.page === 'updates' ? 'page' : undefined}><Download size={18} />Application updates</a>
    </nav>
  </>
}

export function App() {
  const client = useQueryClient()
  const setup = useAPI<{ required: boolean }>('/setup')
  const session = useAPI<Session | null>('/auth/session', { enabled: setup.data?.required === false })
  const instances = useAPI<Instance[]>('/instances', { enabled: !!session.data, interval: 15_000 })
  const [hash, setHash] = useState(window.location.hash)
  const [menuOpen, setMenuOpen] = useState(false)
  const [live, setLive] = useState(false)
  const [logoutBusy, setLogoutBusy] = useState(false)
  const [logoutError, setLogoutError] = useState<unknown>(null)
  const [lastInstanceID, setLastInstanceID] = useState<string>()
  const sidebar = useRef<HTMLElement>(null)
  const leaveGuard = useRef<(() => Promise<boolean>) | undefined>(undefined)
  const route = parseRoute(hash)
  const user = session.data?.user
  useEffect(() => { if (route.instanceID) setLastInstanceID(route.instanceID) }, [route.instanceID])
  useEffect(() => {
    if (!menuOpen) return
    const previousOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    sidebar.current?.querySelector<HTMLElement>('button.close-menu')?.focus()
    function keyboard(event: KeyboardEvent) {
      if (document.querySelector('dialog[open]')) return
      if (event.key === 'Escape') { event.preventDefault(); setMenuOpen(false) }
      if (event.key !== 'Tab') return
      const focusable = sidebar.current?.querySelectorAll<HTMLElement>('a[href], button:not([disabled])')
      if (!focusable?.length) return
      const first = focusable[0], last = focusable[focusable.length - 1]
      if (event.shiftKey && document.activeElement === first) { event.preventDefault(); last.focus() }
      else if (!event.shiftKey && document.activeElement === last) { event.preventDefault(); first.focus() }
    }
    document.addEventListener('keydown', keyboard)
    return () => { document.body.style.overflow = previousOverflow; document.removeEventListener('keydown', keyboard); document.getElementById('navigation-toggle')?.focus() }
  }, [menuOpen])
  useEffect(() => {
    if (typeof window.matchMedia !== 'function') return
    const mobile = window.matchMedia('(max-width: 900px)')
    const changed = () => { if (!mobile.matches) setMenuOpen(false) }
    mobile.addEventListener('change', changed)
    return () => mobile.removeEventListener('change', changed)
  }, [])
  useEffect(() => {
    let current = { hash: window.location.hash, index: window.history.state?.panelNavigationIndex ?? 0 }
    let active = true, pending = false
    let restored: (() => void) | undefined
    let approved: typeof current | undefined
    window.history.replaceState({ ...window.history.state, panelNavigationIndex: current.index }, '')
    async function listener() {
      const next = { hash: window.location.hash, index: window.history.state?.panelNavigationIndex ?? current.index + 1 }
      window.history.replaceState({ ...window.history.state, panelNavigationIndex: next.index }, '')
      if (next.hash === current.hash && next.index === current.index) { restored?.(); restored = undefined; return }
      const delta = next.index - current.index
      if (pending) { window.history.go(-delta); return }
      if (!leaveGuard.current || (approved?.hash === next.hash && approved.index === next.index)) {
        approved = undefined; current = next
        setHash(next.hash); setMenuOpen(false); window.scrollTo({ top: 0 })
        return
      }
      pending = true
      // Undo the traversal before asking, preserving both the draft and the history destination.
      await new Promise<void>(resolve => { restored = resolve; window.history.go(-delta) })
      const allowed = await leaveGuard.current?.() ?? true
      pending = false
      if (active && allowed) { approved = next; window.history.go(delta) }
    }
    window.addEventListener('hashchange', listener)
    return () => { active = false; window.removeEventListener('hashchange', listener) }
  }, [])
  useEffect(() => { setSession(session.data ?? undefined) }, [session.data])
  useEffect(() => {
    const expired = () => { setSession(); client.setQueryData(['/auth/session'], null); client.removeQueries({ predicate: query => !['/setup', '/auth/session'].includes(String(query.queryKey[0])) }) }
    window.addEventListener('session-expired', expired)
    if (session.error instanceof APIError && session.error.status === 401) expired()
    return () => window.removeEventListener('session-expired', expired)
  }, [client, session.error])
  useEffect(() => {
    if (!user || typeof EventSource === 'undefined') return
    const source = new EventSource(`${API}/events`, { withCredentials: true })
    let active = true
    let timer: ReturnType<typeof setTimeout> | undefined
    const invalidate = () => {
      if (!active || timer !== undefined) return
      timer = setTimeout(() => {
        timer = undefined
        if (active) void client.invalidateQueries({ predicate: query => !['/setup', '/auth/session'].includes(String(query.queryKey[0])) })
      }, 300)
    }
    source.onopen = () => { if (active) setLive(true) }
    source.onerror = () => { if (active) setLive(false) }
    source.onmessage = invalidate
    for (const name of ['job', 'instance', 'invalidate']) source.addEventListener(name, invalidate)
    return () => { active = false; source.close(); if (timer !== undefined) clearTimeout(timer); setLive(false) }
  }, [client, user?.id])
  useEffect(() => {
    let title = sections.find(section => section.id === route.page)?.label ?? ({ home: 'Overview', archives: 'Archived instances', jobs: 'Jobs', settings: 'Settings', updates: 'Application updates', new: 'Add an instance', duplicate: 'Duplicate instance' }[route.page] || 'Administration')
    if (setup.isPending) title = 'Connecting to your control panel'
    else if (setup.isError && setup.data === undefined) title = 'Panel connection unavailable'
    else if (setup.data?.required) title = 'Set up your control panel'
    else if (session.isPending) title = 'Checking your session'
    else if (session.isError && session.data === undefined && (!(session.error instanceof APIError) || session.error.status !== 401)) title = 'Session could not be checked'
    else if (!session.data || !user || (session.error instanceof APIError && session.error.status === 401)) title = 'Welcome back'
    else if (route.page === 'home' && instances.data?.length === 0) title = canAdmin(user) ? 'Add an instance' : 'No instances available'
    document.title = `${title} · New Empire`
  }, [route.page, setup.isPending, setup.isError, setup.data?.required, session.isPending, session.isError, session.error, session.data?.user.id, instances.data?.length])
  async function logout() {
    if (leaveGuard.current && !await leaveGuard.current()) return
    setLogoutBusy(true); setLogoutError(null)
    try { await request('/auth/logout', { method: 'POST' }); setSession(); client.clear(); window.location.hash = ''; window.location.reload() } catch (cause) { setLogoutError(cause instanceof Error ? cause : new Error('Could not sign out. Please try again.')) } finally { setLogoutBusy(false) }
  }
  if (setup.isPending) return <main className="boot-screen"><Loading label="Connecting to your control panel…" /></main>
  if (setup.isError && setup.data === undefined) return <main className="boot-screen"><h1>Panel connection unavailable</h1><ErrorNotice error={setup.error} retry={() => { void setup.refetch() }} /></main>
  if (setup.data.required) return <Auth setup />
  if (session.isPending) return <main className="boot-screen"><Loading label="Checking your session…" /></main>
  if (session.isError && session.data === undefined && (!(session.error instanceof APIError) || session.error.status !== 401)) return <main className="boot-screen"><h1>Session could not be checked</h1><ErrorNotice error={session.error} retry={() => { void session.refetch() }} /></main>
  if (!session.data || !user || (session.error instanceof APIError && session.error.status === 401)) return <Auth setup={false} />
  const instance = instances.data?.find(item => item.id === (route.instanceID ?? lastInstanceID)) ?? (!route.instanceID ? instances.data?.[0] : undefined)
  return <ConfirmProvider><a className="skip-link" tabIndex={menuOpen ? -1 : undefined} href="#main-content" onClick={event => { event.preventDefault(); document.getElementById('main-content')?.focus() }}>Skip to content</a><div className="app-shell">
    {menuOpen && <button tabIndex={-1} className="nav-backdrop" aria-label="Close navigation" onClick={() => setMenuOpen(false)} />}
    <aside ref={sidebar} className={`sidebar ${menuOpen ? 'open' : ''}`} role={menuOpen ? 'dialog' : undefined} aria-modal={menuOpen ? true : undefined} aria-label="Main navigation"><a className="brand" href="#/"><span className="brand-mark"><ShieldCheck size={25} aria-hidden="true" /></span><span>New Empire<small>Server Control</small></span></a><Button variant="ghost" className="close-menu" onClick={() => setMenuOpen(false)} aria-label="Close navigation"><X size={21} /></Button>
      <div className="nav-group-label">Instance workspace</div><nav aria-label="Instance pages">{sections.map(section => instance ? <a key={section.id} href={`#/instances/${instance.id}/${section.id}`} className={route.page === section.id ? 'active' : ''} aria-current={route.page === section.id ? 'page' : undefined}><section.icon size={18} aria-hidden="true" />{section.label}</a> : <span className="nav-disabled" key={section.id}><section.icon size={18} aria-hidden="true" />{section.label}</span>)}</nav>
      <PanelNavigation route={route} user={user} instance={instance} />
      <div className="sidebar-foot"><span className={`connection ${live ? 'connected' : ''}`}><span aria-hidden="true" />{live ? 'Live updates connected' : 'Polling available'}</span><small>Isolated instances. Deliberate changes.</small></div>
    </aside>
    <div className="workspace" inert={menuOpen}><header className="topbar"><Button id="navigation-toggle" variant="ghost" className="open-menu" aria-label="Open navigation" aria-expanded={menuOpen} onClick={() => setMenuOpen(true)}><Menu size={22} /></Button><Server size={18} className="instance-icon" aria-hidden="true" /><label className="instance-selector"><span className="sr-only">Selected instance</span><select value={instance?.id ?? ''} onChange={event => { if (event.target.value) window.location.hash = `#/instances/${event.target.value}/${sections.some(section => section.id === route.page) || route.page === 'settings' ? route.page : 'dashboard'}` }}><option value="" disabled>{instances.data?.length ? 'Select an instance' : 'No instances yet'}</option>{instances.data?.map(item => <option value={item.id} key={item.id}>{item.name}</option>)}</select></label>{canAdmin(user) && route.page !== 'home' && <a className="button button-ghost add-instance" href="#/new" aria-label="Add an instance"><Plus size={17} /><span>Add instance</span></a>}<div className="account-menu"><div><strong>{user.username}</strong><small>{user.role}</small></div><Button variant="ghost" aria-label="Sign out" busy={logoutBusy} onClick={() => { void logout() }}><LogOut size={18} /></Button></div></header>
      <main id="main-content" tabIndex={-1} className="main-content">{!!logoutError && <ErrorNotice error={logoutError} />}{setup.isError && <ErrorNotice error={setup.error} stale retry={() => { void setup.refetch() }} />}{session.isError && <ErrorNotice error={session.error} stale retry={() => { void session.refetch() }} />}{instances.isError && <ErrorNotice error={instances.error} stale={instances.data !== undefined} retry={() => { void instances.refetch() }} />}{instances.data !== undefined ? <div key={`${route.instanceID ?? ''}-${route.page}-${route.jobID ?? ''}`}><AppPage route={route} user={user} instances={instances.data} instance={instance} leaveGuard={leaveGuard} /></div> : instances.isPending ? <Loading label="Loading your instances…" /> : null}</main>
      <footer className="workspace-footer"><span>New Empire Server Control</span><span>Source-available · PolyForm Shield 1.0.0</span></footer>
    </div>
  </div></ConfirmProvider>
}
