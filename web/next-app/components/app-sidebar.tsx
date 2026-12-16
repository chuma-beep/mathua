'use client'

import Link from 'next/link'
import { usePathname, useRouter } from 'next/navigation'
import { useRef, useState } from 'react'
import type { AccountBadgeKind } from '../lib/api'
import {
  Bell,
  BookOpen,
  ChartNoAxesColumn,
  Check,
  ChevronDown,
  Compass,
  ChevronsLeft,
  ChevronsRight,
  FileText,
  Folder,
  Handshake,
  House,
  Layers,
  Lightbulb,
  LogOut,
  Mail,
  MessagesSquare,
  Network,
  Pencil,
  Play,
  Plus,
  Settings,
  SunMoon,
  Trophy,
  Users,
  type IconComponent,
  type IconHandle,
} from './icons'
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
  SidebarMenuBadge,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarRail,
  useSidebar,
} from '@/components/ui/sidebar'
import ProfileMenu from './ProfileMenu'
import { useTheme } from '../hooks/useTheme'
import { signOut } from '../lib/auth'

// Navigate group: destinations only. Never Diagnostic / Quiz / Review, 
// those have dedicated cards in main content (no CTA duplication). Review is
// reachable from the header row and the mobile compass instead, which is where
// the full destination list lives; putting it here as well would be exactly the
// duplication this rule exists to prevent.
// Order mirrors lib/nav.ts: Learn leads, then the orientation surfaces.
// Icons come from components/icons, which fixes the box at 16px. The animated set renders a
// div rather than an svg, so a `size-4` class here would silently size nothing and the
// collapsed 44px rail would go ragged.
interface SidebarNavItem {
  label: string
  href: string
  icon: IconComponent
}

const PLUS_NAV_HREFS = new Set(['/course-mapper', '/documents', '/agent'])

const NAV_ITEMS: SidebarNavItem[] = [
  { label: 'Learn', href: '/learn', icon: Play },
  { label: 'Reasoning', href: '/reasoning', icon: Lightbulb },
  { label: 'Courses', href: '/course-mapper', icon: Compass },
  { label: 'Documents', href: '/documents', icon: Folder },
  { label: 'Ask docs', href: '/agent', icon: MessagesSquare },
  { label: 'Approvals', href: '/approvals', icon: Check },
  { label: 'Graph', href: '/graph', icon: Network },
  { label: 'Domains', href: '/domains', icon: Layers },
  { label: 'Leaderboard', href: '/leaderboard', icon: Trophy },
  { label: 'Friends', href: '/friends', icon: Users },
  { label: 'History', href: '/history', icon: ChartNoAxesColumn },
  { label: 'Reports', href: '/reports', icon: FileText },
  { label: 'Settings', href: '/settings', icon: Settings },
]

// Resources group: docs, glossary, contributing, creator's note, how it works.
  // Informational pages only, never Diagnostic / Quiz / Review (no CTA
  // duplication). The glossary is a standalone reference with no progress,
  // XP or gating, so it sits here rather than beside Learn.
  const RESOURCE_ITEMS: SidebarNavItem[] = [
    { label: "What's new", href: '/announcements', icon: Bell },
    { label: 'Docs', href: '/docs', icon: FileText },
    { label: 'Glossary', href: '/glossary', icon: BookOpen },
    { label: 'Contribute', href: '/docs/contributing', icon: Handshake },
    { label: "Creator's note", href: '/note', icon: Pencil },
    { label: 'How it works', href: '/how-it-works', icon: House },
  ]

export interface AppSidebarProps {
  name: string
  studentId: string
  /**
   * Whether to offer the Admin console in the profile photo menu.
   *
   * A convenience and nothing more, the server reads the role on every administrative request,
   * so a learner who types /admin/users reaches the page and is refused by the API with a 403.
   * Omitting this only removes the invitation; it removes no access. It is here because the
   * alternative is an administrator having to know a URL.
   */
  isAdmin?: boolean
  username?: string
  level?: string
  streak?: number
  avatarUrl?: string
  avatarPreset?: number | null
  dueReviews?: number
  /**
   * Whether to offer the Leaderboard entry.
   *
   * Purely presentational: the board is still reachable by URL and the server
   * still anonymises the row. It is here because a learner who turned
   * leaderboards off asked for the surface to go away, not only for their name.
   */
  showLeaderboards?: boolean
  /**
   * Whether to offer the Friends entry. The server gates the whole surface
   * behind MATHUA_FRIENDS, so the navigation follows /api/config rather than
   * implying a page that answers 404. Default false: a failed config read must
   * not advertise a disabled feature.
   */
  showFriends?: boolean
  notificationUnread?: number
  /** Open reports in the moderation queue. Shown on the Admin console item. */
  adminReports?: number
  /**
   * Whether this account has active Mathua Plus access.
   * When explicitly false, the sidebar shows quiet Plus badges on gated tools
   * and an Upgrade to Plus entry in the footer; undefined avoids flashing
   * upgrade chrome while entitlements are loading.
   */
  hasPlus?: boolean
  /** Optional Contributor or Plus symbol shown beside the learner's name when enabled. */
  accountBadge?: AccountBadgeKind | null
  /** Current league tier and qualifying XP so the sidebar PFP shows the user's league frame. */
  leagueTier?: string | null
  leagueWeeklyXp?: number | null
}

export function AppSidebar({
  name,
  studentId,
  username,
  level,
  streak,
  avatarUrl,
  avatarPreset,
  dueReviews = 0,
  isAdmin = false,
  showLeaderboards = true,
  showFriends = false,
  notificationUnread = 0,
  adminReports = 0,
  hasPlus,
  accountBadge,
  leagueTier,
  leagueWeeklyXp,
}: AppSidebarProps) {
  const pathname = usePathname()
  const isGuest = !studentId || studentId.startsWith('guest')
  // Contact is one control, not two destinations: the page and the Discord
  // server answer different needs, so the choice belongs after the click.
  const [contactOpen, setContactOpen] = useState(false)
  // The five reference links are not part of the daily learning loop, so they
  // stay folded away. Eight primary destinations plus one disclosure is a
  // shorter rail than thirteen links, and every reference page remains one
  // click away.
  const [resourcesOpen, setResourcesOpen] = useState(false)
  const router = useRouter()
  const { toggleSidebar } = useSidebar()
  // The theme control used to live only in Header, and /profile does not render one, so this
  // sidebar is the only place a learner can switch light/dark from here. It drives the icon
  // through a ref rather than hover, because a touch device never fires hover.
  const { mounted, toggleTheme } = useTheme()
  const sunMoonRef = useRef<IconHandle>(null)
  // The Reasoning Lab records attempts against an account, so a guest must not
  // be offered the link. The API rejects guest tokens with 403.

  function handleThemeToggle(): void {
    const reduced =
      typeof window !== 'undefined' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches
    if (!reduced) sunMoonRef.current?.startAnimation()
    toggleTheme()
  }

  return (
    <Sidebar collapsible="icon" data-testid="profile-sidebar">
      <SidebarHeader>
        <div className="flex items-center gap-1">
          {/* Collapsed rail: the brand mark doubles as the expand toggle, so it has to *look*
              like a control. Expanded, `λ Mathua` is a link to the hub, the conventional
              meaning of a logo and a separate chevron collapses it. Collapsed, that same λ
              becomes a button, which means the identical glyph is a destination in one state and
              an action in the other. `aria-label` and `title` were the only things saying so, and
              both need a hover, so the role was communicated to nobody until they tapped it.

              The chevron mirrors the collapse chevron: expand and collapse look like the same kind
              of control pointing opposite ways, which is the convention and, unlike convention
              alone, it is visible before you press anything. */}
          <button
            type="button"
            onClick={toggleSidebar}
            aria-label="Expand sidebar"
            title="Expand sidebar"
            className="hidden size-11 shrink-0 flex-col items-center justify-center gap-0.5 font-mono text-sm text-mathua-blue hover:bg-sidebar-accent group-data-[collapsible=icon]:flex"
          >
            <span aria-hidden="true">λ</span>
            <ChevronsRight size={10} className="text-mathua-muted" />
          </button>
          <SidebarMenu className="min-w-0 flex-1 group-data-[collapsible=icon]:hidden">
            <SidebarMenuItem>
              <SidebarMenuButton size="lg" asChild tooltip="Mathua hub">
                <Link href="/profile">
                  <span className="flex size-6 shrink-0 items-center justify-center font-mono text-sm text-mathua-blue" aria-hidden="true">λ</span>
                  <span className="font-mono text-sm text-mathua-blue group-data-[collapsible=icon]:hidden">Mathua</span>
                </Link>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
          {/* Expanded: chevron collapses to icon rail */}
          <button
            type="button"
            onClick={toggleSidebar}
            aria-label="Collapse sidebar"
            title="Collapse sidebar"
            className="flex size-8 shrink-0 items-center justify-center text-mathua-muted hover:bg-sidebar-accent hover:text-mathua-blue group-data-[collapsible=icon]:hidden"
          >
            <ChevronsLeft />
          </button>
        </div>
      </SidebarHeader>

      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupLabel>Navigate</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              {/* The admin console is not here. It lives in the profile photo menu so
                  administration stays out of the daily learning destinations. */}
              {NAV_ITEMS
                .filter((item) => showLeaderboards || item.href !== '/leaderboard')
                .filter((item) => showFriends || item.href !== '/friends')
                // Defer the guest filter until after hydration so the server
                // and first client render agree; otherwise the list shifts.
                .filter((item) => !(mounted && isGuest) || item.href !== '/reasoning')
                .map((item) => {
                  const active = pathname === item.href || pathname.startsWith(item.href + '/')
                  const Icon = item.icon
                  return (
                    <SidebarMenuItem key={item.href}>
                      <SidebarMenuButton asChild isActive={active} tooltip={item.label}>
                        {item.href.startsWith('http') ? (
                          <a href={item.href} target="_blank" rel="noreferrer">
                            <Icon className="shrink-0" />
                            <span className="group-data-[collapsible=icon]:hidden">{item.label}</span>
                          </a>
                        ) : (
                          <Link href={item.href}>
                            <Icon className="shrink-0" />
                            <span className="group-data-[collapsible=icon]:hidden">{item.label}</span>
                          </Link>
                        )}
                      </SidebarMenuButton>
                      {item.href === '/learn' && dueReviews > 0 && (
                        <SidebarMenuBadge>{dueReviews}</SidebarMenuBadge>
                      )}
                      {hasPlus === false && PLUS_NAV_HREFS.has(item.href) && (
                        <SidebarMenuBadge className="font-mono text-[9px] uppercase tracking-wide text-mathua-blue">
                          Plus
                        </SidebarMenuBadge>
                      )}
                    </SidebarMenuItem>
                  )
                })}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
        <SidebarGroup>
          <SidebarGroupContent>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton
                  type="button"
                  tooltip="Resources"
                  aria-expanded={resourcesOpen}
                  onClick={() => setResourcesOpen((open) => !open)}
                >
                  <BookOpen className="shrink-0" />
                  <span className="group-data-[collapsible=icon]:hidden">Resources</span>
                  <ChevronDown
                    className={`ml-auto shrink-0 transition-transform group-data-[collapsible=icon]:hidden ${resourcesOpen ? 'rotate-180' : ''}`}
                  />
                </SidebarMenuButton>
                {resourcesOpen && (
                  <SidebarMenuSub>
                    {RESOURCE_ITEMS.map((item) => {
                      const active = pathname === item.href || pathname.startsWith(item.href + '/')
                      const Icon = item.icon
                      return (
                        <SidebarMenuSubItem key={item.href}>
                          <SidebarMenuSubButton asChild isActive={active}>
                            <Link href={item.href}>
                              <Icon className="shrink-0" />
                              <span className="group-data-[collapsible=icon]:hidden">{item.label}</span>
                            </Link>
                          </SidebarMenuSubButton>
                        </SidebarMenuSubItem>
                      )
                    })}
                    <SidebarMenuSubItem>
                      <SidebarMenuSubButton
                        type="button"
                        isActive={pathname === '/contact'}
                        aria-expanded={contactOpen}
                        onClick={() => setContactOpen((open) => !open)}
                      >
                        <Mail className="shrink-0" />
                        <span className="group-data-[collapsible=icon]:hidden">Contact admins</span>
                        <ChevronDown
                          className={`ml-auto shrink-0 transition-transform group-data-[collapsible=icon]:hidden ${contactOpen ? 'rotate-180' : ''}`}
                        />
                      </SidebarMenuSubButton>
                      {contactOpen && (
                        <SidebarMenuSub>
                          <SidebarMenuSubItem>
                            <SidebarMenuSubButton asChild>
                              <Link href="/contact">
                                <span>Contact page</span>
                              </Link>
                            </SidebarMenuSubButton>
                          </SidebarMenuSubItem>
                          <SidebarMenuSubItem>
                            <SidebarMenuSubButton asChild>
                              <a href="https://discord.gg/hY3n36S3X" target="_blank" rel="noreferrer">
                                <span>Discord server</span>
                              </a>
                            </SidebarMenuSubButton>
                          </SidebarMenuSubItem>
                        </SidebarMenuSub>
                      )}
                    </SidebarMenuSubItem>
                  </SidebarMenuSub>
                )}
              </SidebarMenuItem>
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
        {/* Notifications sits below the reference library because it is a
            mailbox, not a daily learning destination. It stays outside the
            folded Resources disclosure so an unread report is always one
            click away. */}
        <SidebarGroup>
          <SidebarGroupContent>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton
                  asChild
                  isActive={pathname === '/my-reports'}
                  tooltip="Notifications"
                >
                  <Link href="/my-reports">
                    <Bell className="shrink-0" />
                    <span className="group-data-[collapsible=icon]:hidden">Notifications</span>
                    {notificationUnread > 0 && (
                      <>
                        <span className="ml-auto h-2 w-2 shrink-0 rounded-full bg-mathua-red" aria-hidden="true" />
                        <span className="sr-only">
                          {notificationUnread === 1
                            ? '1 unread notification'
                            : `${notificationUnread} unread notifications`}
                        </span>
                      </>
                    )}
                  </Link>
                </SidebarMenuButton>
              </SidebarMenuItem>
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>

      <SidebarFooter>
        <SidebarMenu>
          {hasPlus === false && (
            <SidebarMenuItem>
              <SidebarMenuButton
                asChild
                isActive={pathname === '/upgrade'}
                tooltip="Upgrade to Plus"
                className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint hover:text-mathua-blue group-data-[collapsible=icon]:border-transparent"
              >
                <Link href="/upgrade">
                  <Plus className="shrink-0" aria-hidden="true" />
                  <span className="group-data-[collapsible=icon]:hidden">Upgrade to Plus</span>
                </Link>
              </SidebarMenuButton>
            </SidebarMenuItem>
          )}
          <SidebarMenuItem>
            <ProfileMenu
              name={mounted ? name : 'Guest'}
              studentId={mounted ? studentId : 'guest'}
              username={mounted ? username : 'guest'}
              level={mounted ? level : '1'}
              streak={mounted ? streak : 0}
              avatarUrl={mounted ? avatarUrl : undefined}
              avatarPreset={mounted ? avatarPreset : undefined}
              leagueTier={mounted ? leagueTier : null}
              leagueWeeklyXp={mounted ? leagueWeeklyXp : null}
              isAdmin={mounted ? isAdmin : false}
              adminReports={mounted ? adminReports : 0}
              hasPlus={hasPlus}
              accountBadge={mounted ? accountBadge : null}
            />
          </SidebarMenuItem>
          {mounted && (
            <SidebarMenuItem>
              {/* aria-label, not just tooltip: the label span is display:none in the collapsed
                  rail and the tooltip is a description, so without this the icon-only button has
                  no accessible name in the state most desktop users leave the sidebar in. */}
              <SidebarMenuButton
                tooltip="Toggle theme"
                aria-label="Toggle theme"
                onClick={handleThemeToggle}
              >
                <SunMoon ref={sunMoonRef} size={16} isAnimated={false} aria-hidden="true" />
                <span className="group-data-[collapsible=icon]:hidden">Toggle theme</span>
              </SidebarMenuButton>
            </SidebarMenuItem>
          )}
          <SidebarMenuItem>
            <SidebarMenuButton
              tooltip="Sign out"
              onClick={() => {
                signOut()
                router.push('/login')
              }}
            >
              <LogOut aria-hidden="true" />
              <span className="group-data-[collapsible=icon]:hidden">Sign out</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  )
}
