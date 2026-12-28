# 更新日志

## [Unreleased]

- chore(tree): **M00.F02.I06/I07 树行翻废弃（2026-12-08 人裁① invitations 链全家族退役的树面收口，2026-12-28 批 C 挂账清偿）**——人批 tree-change 提案（废弃类人裁，令牌单笔 Edit 翻行）。门 L5 exit 0（72 条引用完整）。兄弟仓同步：邀请链树面收口 12 仓满格收官（miniprogram/angular/react/flutter 先行批 + 本批 8 仓；android/nextjs/aspnetcore/react-native 已先翻）。
- refactor(members): **邀请成员 M00.F02.I06 代码退役（2026-12-08 人裁① invitations 链全家族退役的代码面收口，2026-12-28 批 C 挂账扫描唯一漏网后端）**——`scripts/gen-shared.sh` regen 生成区（invitations op 消失 + shared 契约推进随批进：AdminUsers_listSysUsers 新面（GET /api/v1/admin/users）、AuthorizeCodeRequest.scope 转必填 string、CreateSysUserRequest.password 转可空）→ 手写面拆除：`tenant_members_impl.go` TenantMembersInviteTenantUser handler、`tenant_members_service.go` Invite() 缝、`family/member_views.go` NestedView（仅 Invite 消费）、`tenant_members_feature_test.go` TestTenantMembersInviteNestedView；password 契约 optional 但创建新用户路径仍必填（nextjs 正源口径，rails 镜像保持）；scope 直传。随批补齐 M01.F05.I01 AdminUsersListSysUsers（2026-11-05 人裁 shared 新 op，本仓 gen stale 让 route-parity 一直没钉出——rails 同款指纹）：`admin_users_impl.go` + `admin_users_service.go`（平台级 JWT、query contains ILIKE username/email、0 基分页、created_at DESC、DTO 无凭据）+ feature 测试两件（401/信封/query contains 大小写不敏感/分页窗口/email 命中；total 相对基线断言不钉种子行数）。TDD：测试先红（L3 编译红取证）→ 实现 → L4 绿。兄弟仓同步：saas-android/miniprogram/angular 批 C 已收官（同批）；rails/laravel/springboot/fastapi/vue/swift/react/flutter 树行 stale 翻废弃提案已备（人批批）。- security(headers)：app 层安全响应头中间件（xr-know-029 chapter-030 加固实做，OWASP 盘点 E1 缺口收口）——`internal/impl/harness/security_headers.go` 新增 withSecurityHeaders（Assemble 装配链 withCORS 外再包一层），全部响应加 `X-Content-Type-Options: nosniff` + `X-Frame-Options: DENY` + `Referrer-Policy: no-referrer`；HTML 文档面（`/api-docs` 前缀路由面）加 `Content-Security-Policy: default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; object-src 'none'; base-uri 'self'`（两处 'unsafe-inline' 有因：index.html 内联 SwaggerUIBundle 引导脚本 + swagger-ui 运行时内联样式；object-src/base-uri 封死零放宽）。对 API JSON 响应零行为扰动（响应头纯增量，body/status/既有头逐字不动）；HSTS 不在 app 层加（TLS 终结=nginx 层已有 max-age=31536000）。feature test 三件：三头全域（200/302/404 全出口）、CSP 仅文档面、既有行为零回归（health 体/文档 302/预检 204 链路穿透）。

- perf(me)：GetMyMenus 四跳授权链合并为单条 INNER JOIN（ch029 修复实录②，xr-know-029 chapter-029 备料 B3 臂）——原 member→member_role→role_menu→sys_menu 四段串行查询每请求 4 次 DB 往返（pprof 实测本函数 alloc cum 737MB 69.34% / CPU cum 42.41%，三端点尾部延迟最厚域）；合并为 `SELECT DISTINCT sys_menu.*` 三 JOIN 单条查询，往返 4→1（四跳依赖链只能单向喂参禁并行化，合并方向即压往返条数）。授权语义逐条保真：member 全量不过滤 status、menu_id 去重（原 Distinct Pluck→SELECT DISTINCT，主键 id 在列集内等价）、悬空 menu_id 由 INNER JOIN 自然滤除、零授权链路空集早退同返空 map；分组建树（clientId 分组/孤儿提升 root/仅根层 sort_order 升序）逐字未动。行为等价验证：同种子同 token/同请求 11 文件响应逐字节 diff 全等（204dc06 修复前态 vs 本笔修复态 A/B，工装 lab/ch029/loadprof2/resp_diff.sh）+ 空集边界（有 membership 无角色用户 menus=`{}` 200）两态同形实测。基准态 204dc06（①③后），压测口径见 receipt-b1/b2/b3。

- perf(render)：camelKey 纯函数记忆化缓存（ch029 修复实录③，xr-know-029 chapter-029 备料 B2 臂）——每响应每键 Split+ToUpper+Builder 全量重算（pprof 实测 Camelize alloc cum 132.55MB，camelKey 分配为主）；sync.Map 缓存+无下划线键直返快路径+总量 8192 封顶护栏（键空间=service map 字面量/DTO 固定 snake 键有限集，无用户可控键路径）。Camelize 契约不动（返回新值/不修改入参/丢 nil 键，map 重建属契约内）。行为等价验证：同 token/同请求 11 文件响应逐字节 diff 全等（工装 lab/ch029/loadprof2/resp_diff.sh）。基准态 ecc62d5（①后），压测口径见 receipt-b1/b2。

- perf(auth)：splitSegments 逐 rune append 改 strings.Split（ch029 修复实录①，xr-know-029 chapter-029 备料 B2 臂）——JWT 验签路径每请求三段各一次 rune 切片扩张+string 转换（pprof 实测本函数 alloc_space 101.10MB flat，本仓源码单项最大，-list 钉 jwt.go rune append 行）；标准库切分语义逐点等价（空串→[""]、段数恒 ≥1、尾点→空尾段，Verify len!=3 判定不受扰）。行为等价验证：同 token/同请求 11 文件响应逐字节 diff 全等（三端点 200/400+六条验签错误路径，工装 lab/ch029/loadprof2/resp_diff.sh）。基准态 5b64e26，压测口径见 receipt-b1/b2。

- chore(pprof)：cmd/server 加最小 pprof 画像采集挂点（ch029 画像采集，xr-know-029 chapter-029 备料 B 臂）——独立回环端口 127.0.0.1:6060（blank import net/http/pprof 落 DefaultServeMux，不触 API mux 面，route-parity 查表不受扰）；runtime.SetBlockProfileRate(1)+SetMutexProfileFraction(1) 显式全量开启（默认 0 采不到 block/mutex）。仅画像用挂点，基线压测数字以 patch 前态为准（口径分立交底见 xr-know-029 receipt-b1）。

- fix(admin-tenants)：租户 DTO status 回填库值（两态 1=active / 其余=suspended），销 ADR-0057「DTO 恒 active 勿修」quirk——2026-12-15 人裁选项 a：CT 断言为准（M96.F02.I63 绝对断言 initech=suspended），go 仓修、禁改 CT。前置核基准：saas_dev 灌库 initech status=0 + nextjs :5101 live 详情/列表双面返回 "suspended"（两态收敛正典=nextjs lib/status.ts tenantStatusFromSmallint）。本仓 docs/adr 无 ADR-0057 文件（空目录仅 .gitkeep），翻案依据落本行。写侧（active→1 其余→0）不动；本仓单测 TestAdminTenantsStatusReadBack 新增钉读侧回填（M00.F01.I01/I03），lifecycle 测试两处 quirk 断言同批翻转。
- chore(ci)：ci.yml 加 contract-baseline job（形状照 saas 正典 laravel adc9bdc，`<self>`=go、端口 5111、起服=go 构建+run 七键 env；node 供三 sibling，本仓无 package.json 故 setup-node 不带 cache: npm——laravel 474b489 首航红同因预防），REQ-2026-046 双闸接线收官（deploy.needs=[test, contract-baseline]）；本地 CT 双靶（nextjs,go）214/214。

- fix(oauth)：POST /oauth/authorize 缺/空 scope 由「200 直接发 code」改为 400 拒绝（不落 code 行）——对齐 2026-12-08 人裁③（shared AuthorizeCodeRequest.scope 必填 @minLength(1)）与 CT tests/oauth.test.ts 钉死语义（fastapi=422、其余栈=400）。校验位置在 client/redirect 校验之后（本仓单测钉死 unknown clientId 优先），scope 为空不落 oauth_code 行。CT 双靶 replay 213/214（唯一红=admin-tenants initech status，ADR-0057 人裁挂账不修）。contract-baseline 接线等人裁后小批挂上（initech 未裁，接线即红堵部署链）。

## v0.2.1-20261027 (2026-10-27)

CORS 白名单中间件补交付（lab-go final review Critical#1 对称面；rails cors.rb 镜像）：

- `internal/impl/harness/cors.go`：SAAS_CORS_ALLOWED_ORIGINS 白名单 fail-fast、预检 204、ACAO 回显 + expose Authorization、非白名单不出 CORS 头
- env 契约 7 key（+.env.test 同键）；deploy go.env 自举 + append_if_missing 补 prod origin；family-env SAAS_CORS scope 纳 go
- 全 suite 8/8 ok，gate exit 0（L0.5 deploy parity 含新键）


格式照 `v<MAJOR>.<MINOR>.<PATCH>-<YYYYMMDD>`（tag 即放行：全量回归绿后打 tag）。

## v0.2.0-20261027 (2026-10-27)

REQ-2026-003 全量业务切片（shared 契约 47 op / 11 tag 全实现）：

- codegen 双链：oapi-codegen v2.8.1 std-http-server 生成区（internal/gen/api）+ GORM DB-First entity 12 表（internal/gen/entity），双幂等门（route-parity + codegen strict）接管
- 基础件：render.Camelize/WriteJSON、errors.{code,message} 映射、auth（HS256 签验/密码校验/守卫+租户缝）、testsupport（单事务 Feature 隔离）
- 11 tag 全落地：auth（登录/登出）、me（whoami/tenants/menus/switch）、tenant-members（CRUD+邀请+状态双写+授权）、tenant-roles、tenant-role-menus（行锁差量）、client-menus、tenant-applications（订阅校验链）、admin-clients、admin-tenants、oauth（authorize 码流 + authorization_code/refresh_token 双 grant、code 一次性消费）、clients 匿名元数据
- env 六键契约（SERVER_PORT/DATABASE_URL/JWT_* 四件）三件套严格相等 + deploy 自举同步
- contract-test 仓 TARGETS 注册 go:5111，live 2-way（springboot 参照）收敛

## v0.1.1-20261026 (2026-10-26)

REQ-2026-002 进 prod deploy 链（ktor/laravel 先例五件套）：

- deploy 五件套：Dockerfile（golang:1.27-alpine builder + CGO_ENABLED=0 静态二进制，alpine:3 runtime）+ .dockerignore + ci.yml（fmt/vet/build/test + 镜像装配冒烟 build+run+/health+405 守卫；deploy job tag 触发）+ deploy/ 脚本 + nginx vhost 模板 + setup-vps.sh
- 绑定地址 `127.0.0.1` → `:port`（容器可达；ktor Netty 默认 0.0.0.0 先例）
- `https://{domain}` 上线（X13={port}，host=container 单层映射，ADR-0018）

## v0.1.0-20261026 (2026-10-26)

REQ-2026-001 健康检查 + 端口装配最小切片——骨架可跑首航：

- `internal/config`：`SERVER_PORT` fail-fast 装配（缺键/非数字/超范围报错，禁默认值兜底）
- `internal/server`：`GET /health` → `{"ok":true,"mode":"go"}`（家族探活契约形状）+ 405 守卫
- `cmd/server`：组合根 `New(addr)`（实机指纹：http.Server 零值 Addr 落默认 :80，必须显式传地址）
- 删 `internal/harness` 空仓锚点包（首个装配包落地）
- live 验收：GET 200 / POST 405 / 缺 env exit 1；门禁 L0-L5 全绿（16 条目 0 软告警）

## [Unreleased]
- chore(cors): SAAS_CORS_ALLOWED_ORIGINS 白名单补 saas-angular prod origin（2026-12-07，
  angular 进切换器七栈注册表前置件，lab-nextjs 30cdb3d / lab-rules 3cf4a3e 同款形状）。
  saas-angular SPA prod 浏览器可切换直连本后端（切换器 knownBackendsFor prod 域名表）。
  deploy 脚本两处（append_if_missing 缺省值 / 新增 origin 级 reconcile loop——go 原无 loop）补 https://saas-angular.xiangru.uk；.env.example dev 表补
  http://localhost:5112（angular dev server）。零代码面改动。兄弟仓同步清单：
  saas-aspnetcore（鉴权根修批同批落）、saas-nextjs（已含 saas-angular reconcile）、
  saas-laravel（ACAO=* 天然放行）、saas-angular（注册表扩容批本批）。

- chore(rename): 系统显示名统一（suite 全家族批）——「实验室管理系统」→「建筑工程实验室管理系统」；「身份平台」名称位（标题/品牌/包描述/UI 标签）→「SaaS 多租户多应用身份平台」，行文短称保留。同批兄弟仓同节奏提交。
