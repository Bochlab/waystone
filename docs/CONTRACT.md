# Internal HTTP contract

Same origin JSON under /api. JSON camelCase. Lists always bare arrays. Errors {"error":"message"}. Successful writes return object or 204. IDs are strings. Browser cookies, API tokens via Authorization Bearer. No special CSRF header, server enforces same origin and JSON on writes.

- GET /api/session public returns {setupRequired:boolean,setupKeyRequired:boolean,open:boolean,anonymous:boolean,oidc:boolean,user: User|null}. open means no auth and automatic admin session. User {id,username,admin:boolean,local:boolean}. anonymous means shared-only resolution when logged out.
- POST /api/setup {username,password,open,anonymous,setupKey} starts session. open ignores credentials. Server seeds "go" provider on migration. No sample shortcuts by default.
- POST /api/login {username,password}, POST /api/logout {}, PUT /api/password {currentPassword,password}
- GET /auth/oidc and callback /auth/callback. Login/setup writes followed by fresh GET session. On auth required navigation server redirects to /?next=encodedLocalPath (UI honors only /s/... on login). GET /auth/oidc?next=... accepts same.
- PUT /api/settings {anonymous:boolean} admin. OIDC configured by environment. open mode change via server configuration or CLI (to decide).
- GET /api/users, POST /api/users {username,password,admin}, DELETE /api/users/{id} admin.
- GET /api/tokens lists own {id,name,createdAt:ISO8601}, POST /api/tokens {name} returns {token:string} once. DELETE /api/tokens/{id}.
- GET /api/providers, POST /api/providers, PUT /api/providers/{id}, DELETE /api/providers/{id} (writes admin only). Provider {id,key,name,template,enabled:boolean,uses:number}. Empty template shows suggestions for unknown keywords. Otherwise unknown input sent to template replacing {q} (entire query). go cannot be deleted/renamed. Built-in templates in frontend only.
- GET /api/shortcuts?q=, POST /api/shortcuts, PUT /api/shortcuts/{id}, DELETE /api/shortcuts/{id}. Shortcut {id,provider,keyword,name,url,aliases:string[],category,tags:string[],personal:boolean,favorite:boolean,uses:number}. provider is key e.g. go. Only admins write shared. Personal shadows shared. PUT /api/shortcuts/{id}/favorite {favorite:boolean} for any visible shortcut. uses read only. Provider key and keyword/aliases lowercase [a-z0-9][a-z0-9._-]{0,63}. URLs http/https only. Shortcut parameters {q} all remaining words, {1} ... {9} positional, escaped for path/query. Missing arguments show suggestion page.
- GET /s/{provider}?q=... redirects, or serves SPA at same path on miss. GET /api/resolve?provider=go&q=... returns {url:string,suggestions:Shortcut[],message:string} (public when anonymous, anonymous suggestions empty for privacy). Empty url on miss. Does not increase uses. UI should render miss even if anonymous.
- GET /api/export?format=json|yaml downloads file. POST /api/import body {data:string} auto-detect YAML/JSON, additive transactional import, returns {shortcuts:number,providers:number}. Exports own personal and shared plus providers for admins, personal only otherwise. 
- Per-device theme, dark/light, sound stored in localStorage. Root SPA, client routes via history or hash, static /assets. 
