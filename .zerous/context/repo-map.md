# Live Workspace Repository Map
Updated: 2026-12-22T07:29:35.608Z | Indexed Files: 150
Go Modules

## Recent Realtime Workspace Changes
- [CREATED] `client/src/_contexts/terminal.tsx` (1h ago) — created (80 lines: TerminalTab, TerminalContextType, TerminalProvider, handleKeyDown)
- [CREATED] `client/src/_contexts/app.tsx` (1h ago) — created (104 lines: AppContextType, AppProvider, saveSetting, useApp)
- [CREATED] `client/src/_components/user-terminal.tsx` (1h ago) — created (229 lines: UserTerminalProps, UserTerminal, handleRestart, handleClear)
- [CREATED] `client/src/_components/terminal-panel.tsx` (1h ago) — created (325 lines: TerminalPanel, TerminalSession, handleResize, resizeTerminal)
- [CREATED] `client/src/_components/system-dashboard.tsx` (1h ago) — created (135 lines: SystemStatus, MetricCardProps, MetricCard, SystemDashboard)
- [CREATED] `client/src/_components/file-editor.tsx` (1h ago) — created (359 lines: FileEditorProps, FileEditor, handleScroll, handleKeyDown)
- [CREATED] `client/src/_components/color-mode-switch.tsx` (1h ago) — created (61 lines: ColorMode, ColorModeSwitch, handlePreferenceChange, handleSystemColorModeChange)
- [CREATED] `client/public/version.json` (1h ago) — created (2 lines: keys)
- [CREATED] `client/public/manifest.json` (1h ago) — created (21 lines: keys)
- [CREATED] `client/public/index.html` (1h ago) — created (46 lines)
- [CREATED] `client/postcss.config.js` (1h ago) — created (7 lines)
- [CREATED] `client/package.json` (1h ago) — created (59 lines: keys)
- [CREATED] `client/components.json` (1h ago) — created (22 lines: keys)
- [CREATED] `client/README.md` (1h ago) — created (71 lines: Getting Started with Create React App, Available Scripts, `npm start`, `npm test`)
- [CREATED] `README.md` (1h ago) — created (163 lines: MThan VPS, Structure, Install service, Reinstall)
- [CREATED] `AGENTS.md` (1h ago) — created (9 lines: Project Rules, Product language)
- [CREATED] `services/vhosts_test.go` (1h ago) — created (196 lines: TestParseCaddyVHosts, TestRemoveCaddySiteBlock, TestRemoveCaddySiteBlockDoesNotMatchDirective, TestParseApacheVHosts)
- [CREATED] `services/vhosts.go` (1h ago) — created (1061 lines: UserCaddyfilePath, ListCaddyUsers, listCaddyUsersInDir, SuspendedUserCaddyfilePath)
- [CREATED] `services/user_suspend.go` (1h ago) — created (285 lines: SuspendedUser, UserSuspendService, NewUserSuspendService, runSuspendCmd)
- [CREATED] `services/user_overview_test.go` (1h ago) — created (31 lines: TestUserHomeSize, TestGetUserOverview)

## File & Symbol Index (with 1-based line ranges)

### `AGENTS.md` (9 lines)
- [L1] `# Project Rules`
- [L3] `## Product language`

### `README.md` (163 lines)
- [L1] `# MThan VPS`
- [L5] `## Structure`
- [L19] `## Install service`
- [L65] `### Reinstall`
- [L73] `### Installer options`
- [L103] `### Service management`
- [L134] `## Podman ownership and boot recovery`
- [L158] `### Upgrading through the admin Update button`

### `client/README.md` (71 lines)
- [L1] `# Getting Started with Create React App`
- [L5] `## Available Scripts`
- [L9] `### `npm start``
- [L17] `### `npm test``
- [L22] `### `npm run build``
- [L32] `### `npm run eject``
- [L42] `## Learn More`
- [L48] `### Code Splitting`
- [L52] `### Analyzing the Bundle Size`
- [L56] `### Making a Progressive Web App`
- [L60] `### Advanced Configuration`
- [L64] `### Deployment`
- [L68] `### `npm run build` fails to minify`

### `client/components.json` (22 lines)
- [L1-L22] `keys: $schema, style, rsc, tsx, tailwind, aliases, iconLibrary`

### `client/package.json` (59 lines)
- [L1-L59] `keys: name, version, private, dependencies, devDependencies, scripts, eslintConfig, browserslist`

### `client/postcss.config.js` (7 lines)

### `client/public/index.html` (46 lines)

### `client/public/manifest.json` (21 lines)
- [L1-L21] `keys: short_name, name, icons, start_url, display, theme_color, background_color`

### `client/public/version.json` (2 lines)
- [L1-L2] `keys: version, buildTime`

### `client/src/_components/color-mode-switch.tsx` (61 lines)
- [L6-L11] `type ColorMode,`
- [L13-L60] `export default function ColorModeSwitch()`
- [L23-L29] `const handlePreferenceChange = (...) =>`
- [L25-L29] `function handleSystemColorModeChange()`

### `client/src/_components/file-editor.tsx` (359 lines | used by: client/src/routes/files/index.tsx)
- [L15-L27] `interface FileEditorProps`
- [L29-L41] `export default function FileEditor(`
- [L70-L74] `const handleScroll = (...) =>`
- [L85-L125] `const handleKeyDown = (...) =>`
- [L127-L140] `const handleSave = (...) =>`
- [L142-L147] `const handleRevert = (...) =>`
- [L149-L156] `const handleClose = (...) =>`

### `client/src/_components/system-dashboard.tsx` (135 lines)
- [L6-L11] `type SystemStatus =`
- [L13-L19] `type MetricCardProps =`
- [L21] `function MetricCard({ icon: Icon, title, value, description, progress }: MetricCardProps)`
- [L46-L126] `export default function SystemDashboard()`
- [L128-L134] `function formatBytes(bytes: number)`

### `client/src/_components/terminal-panel.tsx` (325 lines | used by: client/src/_components/user-terminal.tsx, client/src/main.tsx)
- [L12-L89] `export default function TerminalPanel()`
- [L91-L95] `function TerminalSession(`
- [L163-L184] `const handleResize = (...) =>`
- [L168-L184] `function resizeTerminal()`
- [L228-L249] `export function useResolvedColorMode(): ColorMode`
- [L251-L253] `export function readDocumentColorMode(): ColorMode`
- [L255-L274] `function shortOSName(osName: string)`
- [L276-L324] `export function terminalTheme(colorMode: ColorMode)`

### `client/src/_components/user-terminal.tsx` (229 lines)
- [L15-L17] `interface UserTerminalProps`
- [L19] `export default function UserTerminal({ username }: UserTerminalProps)`
- [L30-L32] `const handleRestart = (...) =>`
- [L34-L37] `const handleClear = (...) =>`
- [L109-L125] `function resizeTerminal()`

### `client/src/_contexts/app.tsx` (104 lines | used by: client/src/_layouts/_components/header.tsx, client/src/_layouts/dashboard.tsx, client/src/main.tsx)
- [L7-L18] `type AppContextType =`
- [L22] `export function AppProvider({ children }: { children: ReactNode })`
- [L27-L35] `const saveSetting = (...) =>`
- [L97-L103] `export function useApp()`

### `client/src/_contexts/terminal.tsx` (80 lines | used by: client/src/_layouts/dashboard.tsx, client/src/main.tsx)
- [L3] `export type TerminalTab = { id: number; username?: string };`
- [L5-L15] `type TerminalContextType =`
- [L19] `export function TerminalProvider({ children }: { children: ReactNode })`
- [L58-L63] `const handleKeyDown = (...) =>`
- [L75-L79] `export function useTerminal()`

### `client/src/_contexts/user.tsx` (158 lines | used by: client/src/_layouts/_components/sidebar.tsx, client/src/_layouts/dashboard.tsx, client/src/main.tsx, client/src/routes/index.tsx)
- [L6-L12] `type UserContextType =`
- [L16-L19] `export function getLoginUrl(): string`
- [L21-L24] `export function clearLoginStorage()`
- [L26-L32] `export function redirectToLogin()`
- [L36-L52] `export function setupAuthInterceptor()`
- [L56] `export function UserProvider({ children }: { children: ReactNode })`
- [L143-L145] `function loginStorageKey()`
- [L147-L149] `function loginStorage(): Storage`
- [L151-L157] `export function useUser()`

### `client/src/_layouts/_components/header.tsx` (498 lines | used by: client/src/_layouts/dashboard.tsx)
- [L8-L11] `type HeaderProps =`
- [L13-L19] `type UpdateInfo =`
- [L21] `export default function Header({ title, onMenuClick }: HeaderProps)`
- [L75-L81] `const handleBeforeUnload = (...) =>`
- [L88-L95] `const handleUpdate = (...) =>`
- [L235-L246] `function UpdateModal(`
- [L395-L399] `function VersionBlock(`
- [L417-L419] `function displayVersion(version?: string, buildTime?: string)`
- [L421-L430] `function formatBuildTime(buildTime?: string)`
- [L432-L451] `async function waitForServer()`
- [L453-L455] `function delay(milliseconds: number)`
- [L457-L459] `function isRestartResponse(status: number)`
- [L461-L473] `async function responseError(response: Response, fallback: string)`
- [L475-L497] `function PodmanSetup()`

### `client/src/_layouts/_components/sidebar.tsx` (193 lines | used by: client/src/_layouts/dashboard.tsx)
- [L21-L25] `type SidebarProps =`
- [L27] `export default function Sidebar({ className = "", isTerminalOpen, onTerminalToggle }: Side`
- [L43-L46] `const handleLogoutClick = (...) =>`

### `client/src/_layouts/_components/ui/button.tsx` (58 lines)
- [L36-L40] `export interface ButtonProps`

### `client/src/_layouts/dashboard.tsx` (138 lines)
- [L10-L18] `type DashboardLayoutProps =`
- [L20-L28] `function DashboardLayoutContent(`
- [L135-L137] `export default function DashboardLayout(props: DashboardLayoutProps)`

### `client/src/_layouts/index.tsx` (10 lines)
- [L3-L5] `type DefaultLayoutProps =`
- [L7] `export default function DefaultLayout({ children }: DefaultLayoutProps)`

### `client/src/_styles/index.css` (70 lines | used by: client/src/index.tsx)

### `client/src/_utils/api.ts` (40 lines)
- [L3-L7] `export type ApiRoute = "apis" | "apps" | "containers" | "login" | "session" | "system" | "`
- [L5-L7] `export type ApiRouteMap = Record<ApiRoute, string>;`

### `client/src/_utils/app-settings.ts` (19 lines)
- [L1-L11] `export const defaultAppName`
- [L5-L11] `export function getAppName()`
- [L13-L18] `export function storeAppName(appName: string)`

### `client/src/_utils/color-mode.ts` (67 lines)
- [L1-L14] `export type ColorMode = "dark" | "light";`
- [L2-L14] `export type ColorModePreference = ColorMode | "system";`
- [L6-L14] `export function getSystemColorMode(): ColorMode`
- [L16-L24] `export function getStoredColorMode(): ColorMode | null`
- [L26-L28] `export function getColorMode(): ColorMode`
- [L30-L33] `export function applyColorMode(colorMode: ColorMode)`
- [L35-L38] `export function setColorMode(colorMode: ColorMode)`
- [L40-L42] `export function getColorModePreference(): ColorModePreference`
- [L44-L52] `export function setColorModePreference(preference: ColorModePreference)`
- [L54-L58] `export function toggleColorMode(colorMode: ColorMode): ColorMode`
- [L60-L66] `export function syncColorModeWithSystem()`

### `client/src/_utils/utils.ts` (7 lines)
- [L4-L6] `export function cn(...inputs: ClassValue[])`

### `client/src/index.tsx` (35 lines)

### `client/src/main.tsx` (38 lines | used by: client/src/index.tsx)
- [L10-L23] `export default function Main()`
- [L25-L37] `function GlobalTerminal()`

### `client/src/reportWebVitals.ts` (16 lines | used by: client/src/index.tsx)

### `client/src/routes/agent/index.tsx` (266 lines | used by: client/src/routes/index.tsx)
- [L16-L21] `interface ChatMessage`
- [L23-L28] `interface ChatSession`
- [L30-L265] `export default function AgentRoute()`
- [L75-L128] `const handleSendMessage = (...) =>`
- [L130-L147] `const handleCreateSession = (...) =>`

### `client/src/routes/apis/index.tsx` (218 lines | used by: client/src/routes/index.tsx, client/src/routes/root/users/index.tsx)
- [L9-L18] `interface APIKey`
- [L20-L23] `export type APIsRouteProps =`
- [L25] `export default function APIsRoute({ embedded = false, owner }: APIsRouteProps = {})`
- [L54-L79] `const createAPI = (...) =>`
- [L210-L212] `function parseAcceptedIPs(value: string)`
- [L214-L217] `function formatDate(value: string)`

### `client/src/routes/apps/index.tsx` (597 lines | used by: client/src/routes/index.tsx)
- [L30-L43] `interface ServerApp`
- [L45-L49] `type ConfigEditorTarget =`
- [L51-L342] `export default function AppsRoute()`
- [L96-L118] `const loadStatuses = (...) =>`
- [L123-L148] `const handleServiceAction = (...) =>`
- [L344-L352] `type ContainerEngineName = "podman";`
- [L346-L352] `type ConfigurationItem =`
- [L416-L420] `function ContainerEngineConfiguration(`
- [L488] `function AppConfigEditorModal({ target, onClose }: { target: ConfigEditorTarget; onClose: `

### `client/src/routes/backup/index.tsx` (1276 lines | used by: client/src/routes/index.tsx, client/src/routes/root/users/index.tsx)
- [L22-L28] `export interface BackupItem`
- [L30-L41] `export interface BackupStorageItem`
- [L43-L46] `interface BackupRouteProps`
- [L55-L61] `function formatBytes(bytes: number): string`
- [L63-L70] `function formatDate(iso: string): string`
- [L72] `export default function BackupRoute({ embedded = false, username }: BackupRouteProps)`
- [L172-L192] `const handleCreateBackup = (...) =>`
- [L194-L212] `const handleDeleteBackup = (...) =>`
- [L214-L232] `const handleRestoreBackup = (...) =>`
- [L234-L239] `const handleDownload = (...) =>`
- [L266-L300] `const handleSaveStorage = (...) =>`
- [L302-L315] `const handleDeleteStorage = (...) =>`

### `client/src/routes/containers/index.tsx` (2935 lines | used by: client/src/routes/index.tsx, client/src/routes/root/users/index.tsx)
- [L38-L53] `export type ContainerRecord =`
- [L55-L58] `export type LinuxUser =`
- [L60-L72] `export type LibraryImage =`
- [L74-L80] `export type UserLimits =`
- [L82-L95] `function formatRuntimeLanguage(runtime?: string): string`
- [L464-L467] `interface ContainersRouteProps`
- [L471-L474] `export default function ContainersRoute(`
- [L486-L494] `function ContainersUserStandalone()`
- [L498-L657] `function ContainersStandalone()`
- [L661-L669] `interface ContainersContentProps`
- [L671-L679] `export function ContainersContent(`
- [L865-L872] `const handleRefresh = (...) =>`
- [L980-L1066] `const handleCreateContainer = (...) =>`
- [L1112-L1129] `const saveDockerfile = (...) =>`
- [L1133-L1153] `const saveTemplatesConfig = (...) =>`
- [L1155-L1160] `const handleToggleTemplate = (...) =>`
- [L1162-L1164] `const handleTogglePolicy = (...) =>`
- [L1166-L1189] `const handleOpenAddTemplate = (...) =>`
- [L1191-L1205] `const handleOpenEditTemplate = (...) =>`
- [L1207-L1257] `const handleSaveTemplateModal = (...) =>`
- [L1259-L1264] `const handleDeleteTemplateConfirmed = (...) =>`
- [L1266-L1281] `const handleResetTemplatesConfirmed = (...) =>`

### `client/src/routes/files/index.tsx` (716 lines | used by: client/src/routes/index.tsx, client/src/routes/root/users/index.tsx)
- [L26-L32] `interface FileItem`
- [L34-L38] `interface DirectoryList`
- [L40-L44] `interface ExplorerContextMenu`
- [L48-L52] `export type FilesRouteProps =`
- [L54-L58] `export default function FilesRoute(`
- [L85-L99] `const fetchFolderContents = (...) =>`
- [L139-L151] `const handleToggleExpand = (...) =>`
- [L159-L183] `const handleSelectNode = (...) =>`
- [L194-L198] `const handleOutsideClick = (...) =>`
- [L200-L202] `const handleKeyDown = (...) =>`
- [L260-L274] `const handleSaveFile = (...) =>`
- [L276-L298] `const createItem = (...) =>`
- [L619-L631] `interface DirectoryTreeNodeProps`
- [L633-L645] `function DirectoryTreeNode(`
- [L650-L655] `const handleToggle = (...) =>`
- [L657-L659] `const handleClick = (...) =>`

### `client/src/routes/index.tsx` (69 lines | used by: client/src/main.tsx)
- [L21] `function ProtectedRoute({ children }: { children: ReactNode })`
- [L35-L68] `export default function AppRoutes()`

### `client/src/routes/login.tsx` (355 lines | used by: client/src/routes/index.tsx)
- [L16-L115] `type LoginStatus = "idle" | "loading" | "success" | "error";`
- [L18-L115] `export default function LoginRoute()`
- [L41-L46] `const handleInputChange = (...) =>`
- [L48-L92] `async function handleSubmit(event: FormEvent<HTMLFormElement>)`
- [L117-L123] `type LoginLayoutProps =`
- [L125-L192] `function UserLoginLayout(props: LoginLayoutProps)`
- [L194-L240] `function RootLoginLayout(props: LoginLayoutProps)`
- [L242-L250] `function LoginForm(`
- [L344-L346] `function loginStorageKey()`
- [L348-L350] `function loginStorage(): Storage`
- [L352-L354] `function appPath(path: string)`

### `client/src/routes/root/index.tsx` (15 lines | used by: client/src/routes/index.tsx)
- [L5-L14] `export default function RootRoutes()`

### `client/src/routes/root/users/index.tsx` (1992 lines | used by: client/src/routes/index.tsx)
- [L45-L56] `interface LinuxUser`
- [L58-L90] `interface UserOverviewData`
- [L92-L96] `interface UserContextMenu`
- [L98-L104] `function formatStorageBytes(bytes: number): string`
- [L106-L112] `function toLocalDateTimeInput(iso?: string): string`
- [L114-L118] `function addMonthsToNowInput(months: number): string`
- [L120] `function formatExpirationBadge(iso?: string): { text: string; tone: "none" | "ok" | "soon"`
- [L136] `export default function UsersRoute()`
- [L234-L246] `const handleSaveExpiration = (...) =>`
- [L254-L282] `const handleConfirmSuspend = (...) =>`
- [L300-L304] `const handleKeyDown = (...) =>`
- [L380-L409] `const handleChangePassword = (...) =>`
- [L422-L456] `const fetchUsers = (...) =>`
- [L513-L543] `const handleSaveLimits = (...) =>`
- [L545-L597] `const handleCreateUser = (...) =>`
- [L599-L607] `const handleCloseModal = (...) =>`
- [L1947] `function AlertCircle({ className }: { className?: string })`
- [L1953-L1957] `type UserSection = "overview" | "files" | "containers" | "vhosts" | "terminal" | "backup" `
- [L1955-L1957] `function userSection(section?: string): UserSection`
- [L1959] `function UserSubItem({ username, section, active, icon: Icon, label }:`
- [L1979] `function UserInfoBox({ icon: Icon, label, value }:`

### `client/src/routes/services/index.tsx` (1201 lines | used by: client/src/routes/index.tsx)
- [L30-L45] `export type DockerService =`
- [L49] `export default function ServicesRoute()`
- [L150-L154] `const handleSelectService = (...) =>`
- [L157-L179] `const handleAction = (...) =>`
- [L182-L208] `const handleDeleteService = (...) =>`
- [L211-L229] `const handleOpenLogs = (...) =>`
- [L232-L259] `const handleOpenDockerfile = (...) =>`
- [L262-L287] `const handleSaveDockerfile = (...) =>`
- [L290-L365] `const handleCreateService = (...) =>`

### `client/src/routes/settings/index.tsx` (363 lines | used by: client/src/routes/index.tsx)
- [L14-L20] `type ColorModePreference,`
- [L17-L358] `type SettingsSection = "general" | "users" | "apps";`
- [L19-L358] `export default function SettingsRoute()`
- [L47-L83] `const saveRootRoute = (...) =>`
- [L111-L115] `const saveAppName = (...) =>`
- [L360-L362] `function settingsSection(section?: string): SettingsSection`

### `client/src/routes/settings/sidebar.tsx` (51 lines | used by: client/src/routes/apps/index.tsx, client/src/routes/settings/index.tsx)
- [L4-L9] `export const availableApps`
- [L9-L11] `type SettingsSection = "general" | "users" | "apps";`
- [L11] `export default function SettingsSidebar({ section, app }: { section: SettingsSection; app?`
- [L35] `function SettingsNavItem({ active, href, icon: Icon, label }:`

### `client/src/routes/tasking/index.tsx` (1296 lines | used by: client/src/routes/index.tsx, client/src/routes/root/users/index.tsx)
- [L28-L40] `export interface CronTask`
- [L42-L48] `export interface UserLimits`
- [L50-L54] `export interface LinuxUser`
- [L56-L59] `interface TaskingRouteProps`
- [L72-L97] `function describeSchedule(schedule: string): string`
- [L99-L108] `function formatDate(iso?: string): string`
- [L112] `export default function TaskingRoute({ embedded = false, username }: TaskingRouteProps = {`
- [L124-L136] `function TaskingUserStandalone()`
- [L140-L327] `function TaskingStandalone()`
- [L331-L339] `interface TaskingContentProps`
- [L341-L349] `export function TaskingContent(`
- [L448-L456] `const handleRefresh = (...) =>`
- [L488-L497] `const handleOpenCreate = (...) =>`
- [L499-L508] `const handleOpenEdit = (...) =>`
- [L510-L575] `const handleSaveTask = (...) =>`
- [L577-L596] `const handleToggleEnabled = (...) =>`
- [L598-L618] `const handleDeleteTask = (...) =>`
- [L620-L653] `const handleRunNow = (...) =>`
- [L655-L659] `const handleCopy = (...) =>`

### `client/src/routes/user/index.tsx` (15 lines | used by: client/src/routes/index.tsx)
- [L5-L14] `export default function UserRoutes()`

### `client/src/routes/vhosts/index.tsx` (931 lines | used by: client/src/routes/index.tsx, client/src/routes/root/users/index.tsx)
- [L27-L35] `type CaddyVHost =`
- [L37-L40] `type EditTarget =`
- [L42-L46] `type LinuxUser =`
- [L50-L53] `export default function VHostsRoute(`
- [L68-L82] `function VHostsUserStandalone()`
- [L86-L190] `function VHostsStandalone()`
- [L194] `function UserCaddyfileEditor({ username }: { username: string })`
- [L284-L289] `function VHostsContent(`
- [L630-L635] `function CaddyEditor(`
- [L723-L727] `function CreateVHostModal(`
- [L756-L803] `const handleSubmit = (...) =>`

### `client/src/runtime.ts` (30 lines | used by: client/src/_contexts/app.tsx, client/src/_contexts/user.tsx, client/src/_layouts/_components/sidebar.tsx, client/src/_utils/api.ts, client/src/main.tsx...)
- [L1-L12] `export type RuntimeMode = "root" | "user";`
- [L3-L12] `export type ClientRuntime =`
- [L15-L17] `interface Window`
- [L20-L29] `export const runtime`

### `client/src/setupTests.ts` (2 lines)

### `client/tailwind.config.js` (72 lines)

### `client/tsconfig.json` (22 lines)
- [L1-L22] `keys: compilerOptions, include`

### `internal/podman/setup.go` (34 lines)
- [L16] `func SetupHost() error                { return runSetup("host") }`
- [L17] `func SetupUser(username string) error { return runSetup("user", username) }`
- [L18-L33] `func runSetup(args ...string) error`

### `internal/podman/setup.sh` (120 lines)

### `internal/podman/setup_test.go` (81 lines)
- [L11-L80] `func TestSetupIsIsolatedIdempotentAndEnablesUserBoot(t *testing.T)`

### `main-ctl.go` (48 lines)
- [L11-L39] `func main()`
- [L41-L47] `func usage()`

### `main.go` (120 lines)
- [L24-L111] `func main()`
- [L113-L119] `func logRequests(logger *slog.Logger, next http.Handler) http.Handler`

### `public/install.sh` (814 lines)

### `routes/api/apis/main.go` (86 lines)
- [L11-L80] `func Handler(sessions *services.SessionService, settings *services.SettingsService) http.H`
- [L82-L85] `func writeJSON(w http.ResponseWriter, payload any)`

### `routes/api/backup/main.go` (110 lines)
- [L14-L82] `func Handler(sessions *services.SessionService, backupSvc *services.BackupService) http.Ha`
- [L84-L109] `func RestoreHandler(sessions *services.SessionService, backupSvc *services.BackupService) `

### `routes/api/backup/storage.go` (63 lines)
- [L11-L62] `func StorageHandler(sessions *services.SessionService, storageSvc *services.BackupStorageS`

### `routes/api/containers/main.go` (165 lines)
- [L11-L21] `func UserHandler(sessions *services.SessionService, containers *services.ContainerService)`
- [L23-L55] `func UserDockerfileHandler(sessions *services.SessionService, containers *services.Contain`
- [L57-L78] `func UserActionHandler(sessions *services.SessionService, containers *services.ContainerSe`
- [L80-L94] `func UserLogsHandler(sessions *services.SessionService, containers *services.ContainerServ`
- [L96-L126] `func UserCreateHandler(sessions *services.SessionService, containers *services.ContainerSe`
- [L128-L155] `func UserTemplatesHandler(sessions *services.SessionService, settings *services.SettingsSe`
- [L157-L159] `func requestSession(r *http.Request, sessions *services.SessionService) (services.Session,`
- [L161-L164] `func writeJSON(w http.ResponseWriter, payload any)`

### `routes/api/files/main.go` (140 lines)
- [L15-L81] `func Handler(sessions *services.SessionService) http.Handler`
- [L83-L130] `func handleMutation(w http.ResponseWriter, r *http.Request, homeDir string, isRoot bool)`
- [L132-L139] `func writeJSON(w http.ResponseWriter, statusCode int, payload any)`

### `routes/api/main.go` (286 lines)
- [L23-L30] `type Dependencies struct`
- [L32-L174] `func Register(mux *http.ServeMux, deps Dependencies)`
- [L176-L178] `func requestSession(r *http.Request, sessions *services.SessionService) (services.Session,`
- [L185-L189] `type loginResponse struct`
- [L191-L194] `type postClient struct`
- [L196-L203] `func newPostClient(baseURL string) postClient`
- [L241-L250] `func writeLoginError(w http.ResponseWriter, err error)`
- [L252-L262] `func setSessionCookie(w http.ResponseWriter, r *http.Request, sessions *services.SessionSe`
- [L264-L272] `func public(next http.Handler) http.Handler`
- [L274-L276] `func noContent(w http.ResponseWriter, r *http.Request)`
- [L278-L285] `func writeJSON(w http.ResponseWriter, statusCode int, payload any)`

### `routes/api/tasking/main.go` (214 lines)
- [L10-L48] `func Handler(sessions *services.SessionService, cronSvc *services.CronTaskService) http.Ha`
- [L50-L88] `func UpdateHandler(sessions *services.SessionService, cronSvc *services.CronTaskService) h`
- [L90-L129] `func ToggleHandler(sessions *services.SessionService, cronSvc *services.CronTaskService) h`
- [L131-L169] `func DeleteHandler(sessions *services.SessionService, cronSvc *services.CronTaskService) h`
- [L171-L213] `func RunHandler(sessions *services.SessionService, cronSvc *services.CronTaskService) http`

### `routes/api/user/limits/main.go` (43 lines)
- [L10-L42] `func Handler(sessions *services.SessionService, limitsSvc *services.UserLimitsService, cro`

### `routes/api/vhost/main.go` (177 lines)
- [L15-L107] `func Handler(sessions *services.SessionService, vhosts *services.VHostService, postBaseURL`
- [L109-L170] `func handleCreateVHost(w http.ResponseWriter, r *http.Request, session services.Session, p`
- [L172-L176] `func writeJSON(w http.ResponseWriter, statusCode int, payload any)`

### `routes/api/vhost/main_test.go` (148 lines)
- [L15-L19] `func setupTestSessions(t *testing.T) *services.SessionService`
- [L21-L32] `func TestHandler_Unauthorized(t *testing.T)`
- [L34-L50] `func TestHandler_Create_MethodNotAllowed(t *testing.T)`
- [L52-L68] `func TestHandler_Create_InvalidBody(t *testing.T)`
- [L70-L127] `func TestHandler_Create_ForwardToPost(t *testing.T)`
- [L129-L147] `func TestHandler_Create_PostUnavailable(t *testing.T)`

### `routes/main.go` (45 lines)
- [L13-L22] `type Dependencies struct`
- [L24-L44] `func Register(mux *http.ServeMux, deps Dependencies)`

### `routes/post/apis/main.go` (100 lines)
- [L11-L94] `func Handler(sessions *services.SessionService, settings *services.SettingsService) http.H`
- [L96-L99] `func writeJSON(w http.ResponseWriter, payload any)`

### `routes/post/apps/config/main.go` (53 lines)
- [L11-L36] `func Handler(sessions *services.SessionService, configs *services.AppConfigService) http.H`
- [L38-L52] `func writeResult(w http.ResponseWriter, result services.AppConfigFile, err error)`

### `routes/post/apps/main.go` (42 lines)
- [L10-L41] `func Handler(sessions *services.SessionService) http.Handler`

### `routes/post/backup/main.go` (116 lines)
- [L14-L88] `func Handler(sessions *services.SessionService, backupSvc *services.BackupService) http.Ha`
- [L90-L115] `func RestoreHandler(sessions *services.SessionService, backupSvc *services.BackupService) `

### `routes/post/backup/storage.go` (64 lines)
- [L11-L63] `func StorageHandler(sessions *services.SessionService, storageSvc *services.BackupStorageS`

### `routes/post/containers/main.go` (192 lines)
- [L12-L31] `func Handler(sessions *services.SessionService, containers *services.ContainerService) htt`
- [L33-L65] `func DockerfileHandler(sessions *services.SessionService, containers *services.ContainerSe`
- [L67-L90] `func ActionHandler(sessions *services.SessionService, containers *services.ContainerServic`
- [L92-L106] `func LogsHandler(sessions *services.SessionService, containers *services.ContainerService)`
- [L108-L131] `func CreateHandler(sessions *services.SessionService, containers *services.ContainerServic`
- [L133-L167] `func TemplatesHandler(sessions *services.SessionService, settings *services.SettingsServic`
- [L169-L186] `func ResetTemplatesHandler(sessions *services.SessionService, settings *services.SettingsS`
- [L188-L191] `func validSession(r *http.Request, sessions *services.SessionService) bool`

### `routes/post/files/main.go` (133 lines)
- [L14-L74] `func Handler(sessions *services.SessionService) http.Handler`
- [L76-L123] `func handleMutation(w http.ResponseWriter, r *http.Request, homeDir string, isRoot bool)`
- [L125-L132] `func writeJSON(w http.ResponseWriter, statusCode int, payload any)`

### `routes/post/login/main.go` (82 lines)
- [L11-L15] `type response struct`
- [L17-L49] `func Handler(auth *services.AuthService, sessions *services.SessionService) http.Handler`
- [L51-L61] `func setSessionCookie(w http.ResponseWriter, r *http.Request, sessions *services.SessionSe`
- [L63-L72] `func writeAuthError(w http.ResponseWriter, err error)`
- [L74-L81] `func writeJSON(w http.ResponseWriter, statusCode int, payload any)`

### `routes/post/main.go` (265 lines)
- [L36-L43] `type Dependencies struct`
- [L45-L133] `func Register(mux *http.ServeMux, deps Dependencies)`
- [L135-L151] `func authenticatedSystemHandler(sessions *services.SessionService, system *services.System`
- [L153-L155] `func postOnly(startup services.StartupConfig, sessions *services.SessionService, next http`
- [L157-L174] `func rootSessionOnly(sessions *services.SessionService, next http.Handler) http.Handler`
- [L176-L185] `func rootOnly(startup services.StartupConfig, next http.Handler) http.Handler`
- [L187-L206] `func sameDomainOrLocalhostOnly(next http.Handler) http.Handler`
- [L208-L218] `func requestSource(r *http.Request) string`
- [L220-L234] `func isAllowedPostSource(r *http.Request, source string) bool`
- [L236-L242] `func hostname(host string) string`
- [L244-L251] `func remoteHost(remoteAddr string) string`
- [L253-L260] `func isLocalhost(host string) bool`
- [L262-L264] `func noContent(w http.ResponseWriter, r *http.Request)`

### `routes/post/ping/main.go` (24 lines)
- [L8-L14] `func Handler() http.Handler`
- [L16-L23] `func writeJSON(w http.ResponseWriter, statusCode int, payload any)`

### `routes/post/services/main.go` (132 lines)
- [L11-L28] `func Handler(sessions *services.SessionService, manager *services.DockerServiceManager) ht`
- [L30-L51] `func ActionHandler(sessions *services.SessionService, manager *services.DockerServiceManag`
- [L53-L67] `func LogsHandler(sessions *services.SessionService, manager *services.DockerServiceManager`
- [L69-L101] `func DockerfileHandler(sessions *services.SessionService, manager *services.DockerServiceM`
- [L103-L126] `func CreateHandler(sessions *services.SessionService, manager *services.DockerServiceManag`
- [L128-L131] `func validSession(r *http.Request, sessions *services.SessionService) bool`

### `routes/post/session/main.go` (33 lines)
- [L10-L23] `func Handler(sessions *services.SessionService) http.Handler`
- [L25-L32] `func writeJSON(w http.ResponseWriter, statusCode int, payload any)`

### `routes/post/settings/main.go` (55 lines)
- [L10-L18] `func Handler(sessions *services.SessionService, settings *services.SettingsService) http.H`
- [L20-L23] `func validSession(r *http.Request, sessions *services.SessionService) bool`
- [L25-L49] `func handle(w http.ResponseWriter, r *http.Request, settings *services.SettingsService)`
- [L51-L54] `func writeJSON(w http.ResponseWriter, payload any)`

### `routes/post/tasking/main.go` (167 lines)
- [L11-L47] `func Handler(sessions *services.SessionService, cronSvc *services.CronTaskService) http.Ha`
- [L49-L74] `func UpdateHandler(sessions *services.SessionService, cronSvc *services.CronTaskService) h`
- [L76-L104] `func ToggleHandler(sessions *services.SessionService, cronSvc *services.CronTaskService) h`
- [L106-L133] `func DeleteHandler(sessions *services.SessionService, cronSvc *services.CronTaskService) h`
- [L135-L166] `func RunHandler(sessions *services.SessionService, cronSvc *services.CronTaskService) http`

### `routes/post/terminal/main.go` (196 lines)
- [L20-L25] `type wsMessage struct`
- [L27-L129] `func Handler(sessions *services.SessionService, startup services.StartupConfig, rootAccess`
- [L131-L137] `func loginShell() *exec.Cmd`
- [L139-L195] `func userShell(target *user.User) *exec.Cmd`

### `routes/post/update/main.go` (80 lines)
- [L13-L23] `func CheckHandler(updateService *services.UpdateService) http.Handler`
- [L25-L40] `func SelfUpdateHandler(updateService *services.UpdateService) http.Handler`
- [L42-L49] `func writeUpdateError(w http.ResponseWriter, err error)`
- [L51-L56] `func scheduleRestart()`
- [L58-L65] `func writeJSON(w http.ResponseWriter, statusCode int, payload any)`
- [L67-L79] `func PodmanSetupHandler(updateService *services.UpdateService) http.Handler`

### `routes/post/user/add/main.go` (136 lines)
- [L19-L22] `type request struct`
- [L26-L29] `type response struct`
- [L31-L113] `func Handler(settings *services.SettingsService) http.Handler`
- [L115-L126] `func generateUsername() (string, error)`
- [L128-L135] `func writeJSON(w http.ResponseWriter, statusCode int, payload any)`

### `routes/post/user/add/main_test.go` (33 lines)
- [L8-L19] `func TestGenerateUsername(t *testing.T)`
- [L21-L32] `func TestUsernamePattern(t *testing.T)`

### `routes/post/user/delete/main.go` (169 lines)
- [L16-L18] `type request struct`
- [L20-L22] `type response struct`
- [L24-L74] `func Handler(settings *services.SettingsService) http.Handler`
- [L76-L104] `func stopUserProcesses(username, uid string)`
- [L106-L110] `func runBestEffort(timeout time.Duration, name string, args ...string)`
- [L112-L117] `func hasUserProcesses(username string) bool`
- [L119-L128] `func waitForNoUserProcesses(username string, timeout time.Duration) bool`
- [L130-L146] `func listRemainingProcesses(username string) string`
- [L148-L159] `func cleanupUserDatabaseRecords(settings *services.SettingsService, username string)`
- [L161-L168] `func writeJSON(w http.ResponseWriter, statusCode int, payload any)`

### `routes/post/user/limits/main.go` (51 lines)
- [L11-L50] `func Handler(sessions *services.SessionService, limitsSvc *services.UserLimitsService) htt`

### `routes/post/user/list/main.go` (51 lines)
- [L10-L41] `func Handler(suspendSvc *services.UserSuspendService) http.Handler`
- [L43-L50] `func writeJSON(w http.ResponseWriter, statusCode int, payload any)`

### `routes/post/user/login/main.go` (60 lines)
- [L11-L14] `type response struct`
- [L16-L39] `func Handler(auth *services.AuthService) http.Handler`
- [L41-L50] `func writeAuthError(w http.ResponseWriter, err error)`
- [L52-L59] `func writeJSON(w http.ResponseWriter, statusCode int, payload any)`

### `routes/post/user/overview/main.go` (35 lines)
- [L11-L25] `func Handler() http.Handler`
- [L27-L34] `func writeJSON(w http.ResponseWriter, statusCode int, payload any)`

### `routes/post/user/password/main.go` (53 lines)
- [L12-L52] `func Handler() http.Handler`

### `routes/post/user/suspend/main.go` (127 lines)
- [L12-L16] `type request struct`
- [L18-L22] `type response struct`
- [L24-L60] `func Handler(suspendSvc *services.UserSuspendService, sessions *services.SessionService, c`
- [L62-L65] `type expirationRequest struct`
- [L67-L117] `func ExpirationHandler(suspendSvc *services.UserSuspendService, sessions *services.Session`
- [L119-L126] `func writeJSON(w http.ResponseWriter, statusCode int, payload any)`

### `routes/post/vhost/main.go` (152 lines)
- [L12-L115] `func Handler(sessions *services.SessionService, vhosts *services.VHostService) http.Handle`
- [L117-L146] `func handleCreate(w http.ResponseWriter, r *http.Request, sessions *services.SessionServic`
- [L148-L151] `func writeJSON(w http.ResponseWriter, payload any)`

### `routes/post/vhost/main_test.go` (87 lines)
- [L13-L17] `func setupTestSessions(t *testing.T) *services.SessionService`
- [L19-L30] `func TestPostVHost_Create_WithoutSession(t *testing.T)`
- [L32-L48] `func TestPostVHost_Create_MethodNotAllowed(t *testing.T)`
- [L50-L66] `func TestPostVHost_Create_InvalidBody(t *testing.T)`
- [L68-L86] `func TestPostVHost_OtherRoutes_RequireRoot(t *testing.T)`

### `schema.sql` (115 lines)

### `scripts/build-ctl.sh` (44 lines)

### `scripts/build.sh` (242 lines)

### `scripts/dev.sh` (68 lines)

### `scripts/push.sh` (24 lines)

### `services/apis.go` (203 lines)
- [L13-L22] `type APIKey struct`
- [L175-L181] `func randomHex(size int) (string, error)`
- [L183-L202] `func validAcceptedIPs(values []string) ([]string, error)`

### `services/apis_test.go` (101 lines)
- [L8-L48] `func TestAPIKeyLifecycle(t *testing.T)`
- [L50-L100] `func TestAPIKeyOwnerIsolation(t *testing.T)`

### `services/app_config.go` (139 lines)
- [L19-L24] `type AppConfigFile struct`
- [L26-L28] `type AppConfigService struct`
- [L30-L43] `func NewAppConfigService() *AppConfigService`
- [L133-L138] `func defaultAppConfig(path string) string`

### `services/app_config_test.go` (38 lines)
- [L10-L29] `func TestAppConfigReadWriteUsesAllowlist(t *testing.T)`
- [L31-L37] `func TestAppConfigRejectsInvalidJSON(t *testing.T)`

### `services/app_install.go` (98 lines)
- [L35-L70] `func InstallApp(name string) error`
- [L72-L79] `func packageManager() string`
- [L81-L86] `func installArguments(manager string, packages []string) []string`
- [L88-L97] `func conciseCommandOutput(output []byte) string`

### `services/app_install_test.go` (26 lines)
- [L8-L15] `func TestInstallArguments(t *testing.T)`
- [L17-L25] `func TestEveryKnownAppHasPackages(t *testing.T)`

### `services/apps.go` (128 lines)
- [L11-L19] `type AppStatus struct`
- [L21-L26] `type appDefinition struct`
- [L36-L64] `func DetectApps() []AppStatus`
- [L66-L80] `func detectedAppVersion(binaries, args []string) string`
- [L82-L89] `func hasBinary(names []string) bool`
- [L91-L104] `func serviceStatus(names []string) (string, bool)`
- [L106-L127] `func ControlService(name, action string) error`

### `services/apps_test.go` (42 lines)
- [L7-L19] `func TestKnownAppsIncludeWebServersAndContainers(t *testing.T)`
- [L21-L27] `func TestPodmanIsNotManagedAsRootService(t *testing.T)`
- [L29-L41] `func TestSemanticVersionPattern(t *testing.T)`

### `services/auth.go` (108 lines)
- [L17-L20] `type LoginCredentials struct`
- [L22-L26] `type AuthenticatedUser struct`
- [L28-L30] `type AuthService struct`
- [L32-L36] `func NewAuthService() *AuthService`

### `services/auth_linux_cgo.go` (41 lines)
- [L20-L40] `func verifyPasswordHash(password string, hash string) (bool, error)`

### `services/auth_nocgo.go` (8 lines)
- [L5-L7] `func verifyPasswordHash(password string, hash string) (bool, error)`

### `services/backup.go` (174 lines)
- [L13-L19] `type BackupItem struct`
- [L21] `type BackupService struct{}`
- [L23-L25] `func NewBackupService() *BackupService`

### `services/backup_storage.go` (160 lines)
- [L14-L25] `type BackupStorage struct`
- [L27-L29] `type BackupStorageService struct`
- [L31-L48] `func NewBackupStorageService(db *sql.DB) (*BackupStorageService, error)`

### `services/container_templates.go` (577 lines)
- [L9-L21] `type LibraryTemplate struct`
- [L23-L26] `type PortMapping struct`
- [L28-L31] `type EnvMapping struct`
- [L33-L36] `type VolumeMapping struct`
- [L38-L41] `type ContainerTemplatesSettings struct`
- [L48] `func DefaultLibraryTemplates() []LibraryTemplate`
- [L495-L518] `func GetContainerTemplatesSettings(settings *SettingsService) (ContainerTemplatesSettings,`
- [L520-L529] `func SaveContainerTemplatesSettings(settings *SettingsService, cfg ContainerTemplatesSetti`
- [L531-L541] `func ResetContainerTemplates(settings *SettingsService) error`
- [L543-L576] `func IsImageAllowed(settings *SettingsService, requestedImage string) bool`

### `services/container_templates_test.go` (102 lines)
- [L9-L24] `func setupTestSettings(t *testing.T) *SettingsService`
- [L26-L38] `func TestDefaultContainerTemplates(t *testing.T)`
- [L40-L101] `func TestSaveAndResetContainerTemplates(t *testing.T)`

### `services/containers.go` (1245 lines)
- [L28-L31] `type ContainerDockerfile struct`
- [L33-L48] `type Container struct`
- [L50-L59] `type AppMeta struct`
- [L61-L77] `func readAppMeta(dir string) (AppMeta, bool)`
- [L79-L90] `func chownUser(path string, linuxUser LinuxUser)`
- [L92-L103] `func writeAppMeta(dir string, meta AppMeta, linuxUser LinuxUser) error`
- [L114-L125] `func findComposeFile(dir string) (string, bool)`
- [L127-L137] `func detectPodmanDefinitionRuntime(dir string) (string, bool)`
- [L139-L256] `func resolveAppsForOwner(owner, htdocsDir string, rawContainers []Container) []Container`
- [L258-L275] `func detectDefaultAppImage(dir, runtime string) string`
- [L277-L279] `type containerCommandRunner interface`
- [L281-L283] `type containerTimeoutRunner interface`
- [L285] `type timedContainerCommandRunner struct{}`
- [L302-L305] `type ContainerService struct`
- [L307-L309] `func NewContainerService() *ContainerService`
- [L675-L709] `func containerDockerfilePathFromInspect(output []byte, engine, owner string) (string, erro`
- [L711-L724] `func readContainerDockerfile(path string) (ContainerDockerfile, error)`
- [L726-L759] `func writeContainerDockerfile(path, content string) (ContainerDockerfile, error)`
- [L761-L765] `func pathWithin(path, root string) bool`
- [L767-L782] `func checkContainerOwnerAccess(owner string) error`
- [L784-L815] `func podmanOwnerCommand(owner string, args ...string) (string, []string, error)`
- [L816-L821] `func validatePodmanEngine(engine string) error`
- [L839-L850] `type CreateContainerInput struct`
- [L852-L923] `func buildCreateContainerArgs(input CreateContainerInput) ([]string, error)`
- [L1079-L1090] `func containerActionArgs(id, action string) ([]string, error)`
- [L1092-L1095] `func isCurrentUser(username string) bool`
- [L1106-L1119] `func containerPorts(value any) []string`
- [L1121-L1136] `func parsePodmanContainers(output []byte, owner string) []Container`
- [L1138-L1150] `func textField(item map[string]any, key string) string`
- [L1152-L1159] `func firstTextField(item map[string]any, keys ...string) string`
- [L1161-L1166] `func firstName(item map[string]any) string`
- [L1168-L1181] `func joinedField(value any) string`
- [L1183-L1211] `func podmanPorts(value any) []string`
- [L1213-L1222] `func numberText(value any) string`
- [L1224-L1232] `func formatCreatedAt(value any) string`

### `services/containers_test.go` (197 lines)
- [L10-L32] `func TestParseRootPodmanContainers(t *testing.T)`
- [L34-L56] `func TestParsePodmanContainers(t *testing.T)`
- [L58-L72] `func TestContainerActionArgs(t *testing.T)`
- [L74-L108] `func TestBuildCreateContainerArgs(t *testing.T)`
- [L110-L180] `func TestResolveAppsForOwnerFiltersNonPodmanFolders(t *testing.T)`
- [L182-L195] `func TestFindComposeFile(t *testing.T)`

### `services/cron_tasks.go` (415 lines)
- [L17-L29] `type CronTask struct`
- [L38-L49] `func ValidateCronSchedule(schedule string) error`
- [L51-L53] `type cronCommandRunner interface`
- [L55] `type execCronRunner struct{}`
- [L65-L69] `type CronTaskService struct`
- [L71-L96] `func NewCronTaskService(db *sql.DB, limits *UserLimitsService) (*CronTaskService, error)`

### `services/cron_tasks_test.go` (158 lines)
- [L12-L15] `type mockCronRunner struct`
- [L17-L21] `func newMockCronRunner() *mockCronRunner`
- [L55-L157] `func TestCronTaskService(t *testing.T)`

### `services/docker_services.go` (537 lines)
- [L17-L20] `type DockerServiceManager struct`
- [L22-L27] `func NewDockerServiceManager() *DockerServiceManager`
- [L47-L50] `type dockerRawContainer struct`
- [L52-L72] `func parseDockerLabels(raw any) map[string]string`
- [L74-L130] `func parseDockerContainers(output []byte) []dockerRawContainer`
- [L140-L150] `func detectDockerServiceRuntime(dir string) string`
- [L531-L536] `func dockerCommandError(output []byte, err error) error`

### `services/docker_services_test.go` (132 lines)
- [L10-L14] `type fakeDockerRunner struct`
- [L29-L78] `func TestDockerServiceManagerListMatchesFoldersAndLabels(t *testing.T)`
- [L80-L131] `func TestDockerServiceManagerActionsAndDefinitionFiles(t *testing.T)`

### `services/files.go` (368 lines)
- [L13-L19] `type FileInfo struct`
- [L21-L25] `type DirectoryList struct`
- [L30-L60] `func CreateFileItem(parentPath, name, homeDir string, isRoot, directory bool) error`
- [L62-L83] `func RenameFileItem(path, name, homeDir string, isRoot bool) (string, error)`
- [L85-L91] `func DeleteFileItem(path, homeDir string, isRoot bool) error`
- [L93-L96] `func validFileName(name string) bool`
- [L98-L100] `func AllowedFilePath(path, homeDir string, isRoot bool) (string, error)`
- [L102-L118] `func allowedFilePath(path, homeDir string, isRoot bool) (string, error)`
- [L120-L167] `func DuplicateFileItem(srcPath, homeDir string, isRoot bool) (string, error)`
- [L169-L183] `func mutableFilePath(path, homeDir string, isRoot bool) (string, error)`
- [L185-L208] `func ensureResolvedInHome(path, homeDir string) error`
- [L210-L233] `func SaveFileContent(filePath string, content string, homeDir string, isRoot bool) error`
- [L235-L295] `func ListDirectory(requestedPath string, homeDir string, isRoot bool) (DirectoryList, erro`
- [L297-L301] `type FileContent struct`
- [L303-L367] `func GetFileContent(filePath string, homeDir string, isRoot bool) (FileContent, error)`

### `services/files_test.go` (54 lines)
- [L9-L53] `func TestSaveFileContent(t *testing.T)`

### `services/health.go` (22 lines)
- [L3-L5] `type HealthService struct`
- [L7-L10] `type HealthStatus struct`
- [L12-L14] `func NewHealthService(env string) *HealthService`

### `services/linux_user_home_test.go` (77 lines)
- [L9-L54] `func TestProvisionUserHomeCreatesDefaultDirectories(t *testing.T)`
- [L56-L76] `func TestProvisionUserContainersConfigPreservesCustomSettings(t *testing.T)`

### `services/linux_users.go` (235 lines)
- [L20-L65] `func ProvisionUserContainersConfig(home string, uid, gid int) error`
- [L67-L96] `func ProvisionUserHome(home string, uid, gid int) error`
- [L98-L109] `type LinuxUser struct`
- [L111-L122] `func HomeUser(username string) (LinuxUser, bool, error)`
- [L124-L126] `func HomeUsers() ([]LinuxUser, error)`
- [L128-L134] `func HomeUsersWithAccess() ([]LinuxUser, error)`
- [L136-L159] `func userAccessFromShadow(users []LinuxUser, shadowPath string) ([]LinuxUser, error)`
- [L161-L166] `func passwordAccessState(hash string) (bool, bool)`
- [L168-L202] `func homeUsersIn(homeRoot string, passwdUsers map[string]passwdUser) ([]LinuxUser, error)`
- [L204-L208] `type passwdUser struct`
- [L210-L234] `func passwdUsersByName() map[string]passwdUser`

### `services/linux_users_test.go` (63 lines)
- [L9-L33] `func TestUserAccessFromShadow(t *testing.T)`
- [L35-L61] `func TestHomeUsersIncludesEveryDirectory(t *testing.T)`

### `services/podman_migration.go` (70 lines)
- [L13-L16] `type PodmanSetupStatus struct`
- [L17-L22] `type PodmanMigration struct`
- [L24-L33] `func NewPodmanMigration(settings *SettingsService) *PodmanMigration`

### `services/podman_migration_test.go` (80 lines)
- [L11-L20] `func migrationSettings(t *testing.T) *SettingsService`
- [L21-L33] `func waitMigration(t *testing.T, m *PodmanMigration) PodmanSetupStatus`
- [L34-L58] `func TestPodmanMigrationRunsOnceAndSerializesRetry(t *testing.T)`
- [L59-L79] `func TestPodmanMigrationFailureIsVisibleAndRetriesAfterRestart(t *testing.T)`

### `services/podman_owner_test.go` (58 lines)
- [L10-L21] `func TestDockerEngineIsRejectedBeforeAnyCommand(t *testing.T)`
- [L22-L48] `func TestPodmanOwnerEnvironmentDoesNotInheritOtherAccounts(t *testing.T)`
- [L49-L57] `func TestNewContainersRestartAfterRebootByDefault(t *testing.T)`

### `services/root.go` (217 lines)
- [L13-L23] `type StartupConfig struct`
- [L25-L27] `type StartupService interface`
- [L29] `type RootService struct{}`
- [L31-L37] `func NewStartupService() StartupService`
- [L39-L41] `func NewRootService() *RootService`
- [L47-L63] `func startupConfig(mode string, isRoot bool) StartupConfig`
- [L65-L98] `func loadOrInitializePort() int`
- [L100-L123] `func defaultPortFromEnv() int`
- [L125-L142] `func readOSRelease() map[string]string`
- [L144-L152] `func osName(release map[string]string) string`
- [L154-L194] `func osBranch(release map[string]string) string`
- [L196-L199] `func exists(path string) bool`
- [L201-L207] `func getEnv(key, fallback string) string`
- [L209-L216] `func username(uid int) string`

### `services/router/client.go` (251 lines)
- [L18-L27] `type ClientRuntime struct`
- [L29-L54] `func Register(mux *http.ServeMux, startup services.StartupConfig, sessions *services.Sessi`
- [L56-L62] `func PostBaseURL(startup services.StartupConfig) string`
- [L64-L74] `func newClientRuntime(startup services.StartupConfig) ClientRuntime`
- [L76-L139] `func clientHandler(runtime ClientRuntime, sessions *services.SessionService, settings *ser`
- [L141-L156] `func fileExistsInFS(f fs.FS, name string) bool`
- [L158-L167] `func serveEmbeddedIndex(w http.ResponseWriter, f fs.FS, runtime ClientRuntime)`
- [L169-L178] `func serveClientIndex(w http.ResponseWriter, indexPath string, runtime ClientRuntime)`
- [L180-L193] `func injectClientRuntime(indexHTML []byte, runtime ClientRuntime) []byte`
- [L195-L219] `func clientPath(clientDir string, urlPath string) (string, bool)`
- [L221-L228] `func fileExists(path string) bool`
- [L230-L232] `func isIndexFile(path string) bool`
- [L234-L250] `func internalBaseURL(addr string) string`

### `services/router/root.go` (70 lines)
- [L12-L69] `func registerRootRoutes(mux *http.ServeMux, runtime ClientRuntime, sessions *services.Sess`

### `services/router/root_test.go` (78 lines)
- [L14-L77] `func TestDynamicRootRoute(t *testing.T)`

### `services/router/user.go` (22 lines)
- [L10-L21] `func registerUserRoutes(mux *http.ServeMux, runtime ClientRuntime, sessions *services.Sess`

### `services/session.go` (212 lines)
- [L23-L29] `type Session struct`
- [L31-L36] `type SessionService struct`
- [L38-L46] `func NewSessionService() *SessionService`
- [L150-L157] `func sessionToken() (string, error)`
- [L159-L170] `func sessionStorePath() string`

### `services/session_test.go` (120 lines)
- [L12-L32] `func TestSessionPersistsToDisk(t *testing.T)`
- [L34-L44] `func TestSessionRejectsRootModeForRegularUser(t *testing.T)`
- [L46-L56] `func TestSessionRejectsUserModeForRoot(t *testing.T)`
- [L58-L83] `func TestSessionInvalidatesPersistedRootModeForRegularUser(t *testing.T)`
- [L85-L119] `func TestSeparateRootAndUserSessions(t *testing.T)`

### `services/settings.go` (199 lines)
- [L15-L19] `type SettingsService struct`
- [L21-L99] `func NewSettingsService() (*SettingsService, error)`
- [L138-L151] `func CleanRoutePrefix(p string) string`
- [L153-L175] `func IsReservedRoutePrefix(name string) bool`
- [L189-L198] `func settingsDBPath() string`

### `services/settings_test.go` (83 lines)
- [L8-L31] `func TestSettingsServiceCreatesAndUpdatesSettings(t *testing.T)`
- [L33-L41] `func TestSettingsDBPathUsesUserHome(t *testing.T)`
- [L43-L82] `func TestSettingsServiceRootRoute(t *testing.T)`

### `services/settings_validation.go` (59 lines)
- [L14-L58] `func ValidSetting(key, value string) bool`

### `services/system.go` (275 lines)
- [L15-L20] `type SystemStatus struct`
- [L22-L26] `type CPUStatus struct`
- [L28-L32] `type MemoryStatus struct`
- [L34-L39] `type StorageStatus struct`
- [L41-L44] `type NetworkStatus struct`
- [L46-L49] `type userStorageCacheEntry struct`
- [L51-L54] `type SystemService struct`
- [L56-L60] `func NewSystemService() *SystemService`
- [L142-L160] `func cpuStatus() (CPUStatus, error)`
- [L162-L188] `func cpuTimes() (idle, total uint64, err error)`
- [L190-L205] `func cpuModel() string`
- [L207-L230] `func memoryStatus() (MemoryStatus, error)`
- [L232-L245] `func storageStatus(path string) (StorageStatus, error)`
- [L247-L274] `func networkStatus() (NetworkStatus, error)`

### `services/system_test.go` (41 lines)
- [L9-L25] `func TestSystemServiceStatusForUserHidesTotalVPSStorage(t *testing.T)`
- [L27-L40] `func TestUserStorageStatusCachesResult(t *testing.T)`

### `services/update.go` (237 lines)
- [L19-L24] `type UpdateResult struct`
- [L26-L32] `type UpdateCheckResult struct`
- [L34-L44] `type UpdateService struct`
- [L46-L55] `func NewUpdateService(localVersion, localBuildTime string) *UpdateService`
- [L177-L188] `func updateInstallPath() string`
- [L190-L210] `func replaceFile(srcPath, dstPath string) error`
- [L212-L236] `func validateLinuxExecutable(path string) error`

### `services/user.go` (12 lines)
- [L3] `type UserService struct{}`
- [L5-L7] `func NewUserService() *UserService`

### `services/user_limits.go` (106 lines)
- [L11-L16] `type UserLimits struct`
- [L23-L25] `type UserLimitsService struct`
- [L27-L37] `func NewUserLimitsService(db *sql.DB) (*UserLimitsService, error)`

### `services/user_limits_test.go` (73 lines)
- [L10-L72] `func TestUserLimitsService(t *testing.T)`

### `services/user_overview.go` (144 lines)
- [L12-L18] `type UserOverview struct`
- [L20-L25] `type UserContainersOverview struct`
- [L27-L30] `type UserVHostsOverview struct`
- [L32-L39] `type UserStorageOverview struct`
- [L41-L119] `func GetUserOverview(username string) UserOverview`
- [L121-L143] `func UserHomeSize(path string) uint64`

### `services/user_overview_test.go` (31 lines)
- [L9-L20] `func TestUserHomeSize(t *testing.T)`
- [L22-L30] `func TestGetUserOverview(t *testing.T)`

### `services/user_suspend.go` (285 lines)
- [L14-L18] `type SuspendedUser struct`
- [L20-L22] `type UserSuspendService struct`
- [L24-L43] `func NewUserSuspendService(db *sql.DB) (*UserSuspendService, error)`
- [L280-L284] `func runSuspendCmd(timeout time.Duration, name string, args ...string) ([]byte, error)`

### `services/vhosts.go` (1061 lines)
- [L28-L30] `func UserCaddyfilePath(username string) string`
- [L32-L34] `func ListCaddyUsers() []string`
- [L36-L66] `func listCaddyUsersInDir(dir string) []string`
- [L68-L70] `func SuspendedUserCaddyfilePath(username string) string`
- [L72-L76] `func reloadCaddyConfig()`
- [L78-L92] `func CreateUserCaddyfile(username string) error`
- [L94-L103] `func DeleteUserCaddyfile(username string) error`
- [L105-L150] `func SuspendUserCaddyfile(username string) error`
- [L152-L172] `func UnsuspendUserCaddyfile(username string) error`
- [L174] `func extractCaddySiteAddresses(content string) []string`
- [L238-L245] `func buildSuspendedCaddyfile(originalContent string) string`
- [L247-L311] `func EnsureCaddyMThanUsers() error`
- [L313-L318] `type PublicPort struct`
- [L320-L330] `type VHost struct`
- [L332-L340] `type VHostSummary struct`
- [L342-L346] `type VHostStatus struct`
- [L348-L350] `type commandRunner interface`
- [L352] `type timedCommandRunner struct{}`
- [L360-L362] `type VHostService struct`
- [L364-L367] `func NewVHostService() *VHostService`
- [L463-L470] `type CreateVHostInput struct`
- [L474-L481] `func CleanHostname(h string) string`
- [L483-L507] `func parseTargetPort(input CreateVHostInput) (string, error)`
- [L509-L549] `func GenerateCaddySiteBlock(input CreateVHostInput) (string, error)`
- [L702] `func removeCaddySiteBlock(content, hostname string) (string, bool)`
- [L788-L805] `func serverForPort(output string, port int) (string, bool)`
- [L809-L819] `func parseApacheVHosts(output string) []VHost`
- [L821-L848] `func parseCaddyVHosts(output []byte, configFile string) []VHost`
- [L850-L858] `func caddyRouteHosts(route map[string]any) []string`
- [L860-L890] `func caddyRouteTargets(value any) ([]string, []string)`
- [L892-L899] `func nestedMap(value map[string]any, keys ...string) map[string]any`
- [L901] `func anyArray(value any) []any { result, _ := value.([]any); return result }`
- [L902-L910] `func stringArray(value any) []string`
- [L912-L919] `func listensTLS(listen []string) bool`
- [L921-L941] `func mergeVHosts(input []VHost) []VHost`

### `services/vhosts_test.go` (196 lines)
- [L13-L34] `func TestParseCaddyVHosts(t *testing.T)`
- [L36-L45] `func TestRemoveCaddySiteBlock(t *testing.T)`
- [L47-L53] `func TestRemoveCaddySiteBlockDoesNotMatchDirective(t *testing.T)`
- [L55-L66] `func TestParseApacheVHosts(t *testing.T)`
- [L68-L77] `func TestServerForPort(t *testing.T)`
- [L79-L90] `func TestCaddyConstants(t *testing.T)`
- [L92-L107] `func TestExtractCaddyHostnames(t *testing.T)`
- [L109] `func TestGenerateCaddySiteBlock(t *testing.T)`
- [L153] `func TestBuildSuspendedCaddyfile(t *testing.T)`
- [L179-L195] `func TestListCaddyUsersInDir(t *testing.T)`