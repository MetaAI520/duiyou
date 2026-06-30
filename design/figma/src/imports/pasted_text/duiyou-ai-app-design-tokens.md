Figma Make 提示词：队友（duiyou）AI原生社交APP 全页面生成（v1.1）
〇、项目身份卡

Plain Text

产品名称：队友（duiyou）
产品类型：AI原生社交APP
目标平台：iOS（iPhone 14/15 Pro基准375×812px） + Android（Material Design适配）
兼容要求：同时兼容iOS和Android双平台，使用跨平台一致的视觉语言，不同平台仅适配系统级差异（状态栏/安全区/导航栏高度/字体回落）
设计范式：AI-Native（P1-P8强制执行）
核心设计哲学：AI是第三主体 —— 视觉系统必须能让人一眼分辨「这是AI说的」「这是真人说的」「这是系统说的」
交互范式：Chat-First —— 打开APP第一眼看到的是聊天列表，不是菜单/表单
设计系统版本：v1.0.0-r1
平台兼容规范

Plain Text

iOS基准：375×812px（iPhone 14 Pro），状态栏44px，底部安全区34px，TabBar 56px
Android基准：360×800px（主流分辨率），状态栏24dp，底部导航栏56dp
字体回落：iOS优先PingFang SC/SF Pro → Android回落Noto Sans SC/Roboto
图标：统一使用Figma原生图标，不引入外部图标库依赖
安全区：iOS使用Safe Area，Android使用WindowInsets
导航栏：iOS大标题模式（可选），Android标准TopAppBar
一、全局设计系统（Design Tokens）
1.1 品牌色（Primary — 队友橙）

Plain Text

--brand-50:  #FFF4EB (Light) / #2A1A0E (Dark) — 极浅底
--brand-100: #FFE3CC (Light) / #3A2415 (Dark) — 选中态背景
--brand-300: #FFB47A (Light) / #FFA86A (Dark) — 悬浮态
--brand-500: #FF7A3D (Light) / #FF7A3D (Dark) — 主品牌色（核心按钮/AI气泡）
--brand-600: #E85D1F (Light) / #FF6B2C (Dark) — 按下态
--brand-700: #B8451A (Light) / #C2541F (Dark) — 强调文字
--brand-gradient: linear-gradient(135deg, #FF7A3D 0%, #FF4D8D 100%) — AI气泡/品牌渐变
--gradient-green: linear-gradient(135deg, #1FAA59 0%, #0D9488 100%) — 密友绿渐变
--gradient-blue: linear-gradient(135deg, #1C7ED6 0%, #6366F1 100%) — 好友蓝渐变
--gradient-neutral: linear-gradient(135deg, #868E96 0%, #495057 100%) — 匹配者灰渐变
--milestone-gold: #D4A017 (Light) / #F5C842 (Dark) — 里程碑金
--notification-dot: #E03131 (Light) / #FF5A5A (Dark) — 通知红点
1.2 语义色

Plain Text

--success-500: #1FAA59 (Light) / #2BD171 (Dark) — 匹配成功/已送达
--warning-500: #F59E0B (Light) / #FBB040 (Dark) — 预警
--danger-500:  #E03131 (Light) / #FF5A5A (Dark) — 错误/熔断
--info-500:    #1C7ED6 (Light) / #4DABF7 (Dark) — 提示/系统通知
--crisis-500:  #C92A2A (Light) / #FF4D4D (Dark) — 自残/自杀熔断专用色
1.3 中性色（10级灰阶）

Plain Text

--n-0:   #FFFFFF (Light) / #0A0A0C (Dark) — 纯背景/气泡
--n-50:  #F8F9FA (Light) / #15151A (Dark) — 页面底色
--n-100: #F1F3F5 (Light) / #1E1E25 (Dark) — 卡片/输入框底
--n-200: #E9ECEF (Light) / #2A2A33 (Dark) — 分割线
--n-300: #DEE2E6 (Light) / #3A3A45 (Dark) — 边线
--n-400: #ADB5BD (Light) / #5C5C68 (Dark) — 占位符
--n-500: #868E96 (Light) / #7C7C88 (Dark) — 次级文字
--n-600: #495057 (Light) / #A6A6B0 (Dark) — 正文
--n-700: #343A40 (Light) / #D8D8E0 (Dark) — 标题
--n-900: #212529 (Light) / #FFFFFF (Dark) — 最高对比
1.4 字体系统

Plain Text

中文字族：PingFang SC (iOS) / Noto Sans SC (Android)
英文字族：SF Pro Text (iOS) / Roboto (Android)
数字字族：SF Pro Display (iOS) / Roboto (Android) — 等宽数字

字号体系（Major Third 1.25）：
--text-display: 32px/40px Bold — 启动页标题
--text-h1:      24px/32px Bold — 页面标题
--text-h2:      20px/28px Semibold — 区块标题
--text-h3:      18px/26px Semibold — 卡片标题
--text-body-lg: 16px/24px Regular — 重要正文
--text-body:    14px/22px Regular — 默认正文
--text-body-sm: 13px/20px Regular — 辅助说明
--text-caption: 12px/18px Regular — 标签/时间戳
--text-micro:   11px/16px Medium — 单位/角标
1.5 间距网格（4pt Baseline Grid）

Plain Text

--space-1:  2px   — 极小间距
--space-2:  4px   — 文字行内间距
--space-3:  8px   — 元素内紧凑间距
--space-4:  12px  — 列表项间距
--space-5:  16px  — 基础间距（卡片内边距）
--space-6:  20px  — 卡片间距
--space-7:  24px  — 区块间距
--space-8:  32px  — 大区块间距
--space-9:  40px  — 页面顶部安全间距
--space-10: 48px  — 页面区块分隔
--space-11: 64px  — 页面顶部Hero
--space-12: 80px  — 页面底部安全间距

复合规则：
卡片内边距 = 16px，卡片间距 = 20px，区块间距 = 24px
页面左右安全边距 = 16px，聊天气泡间 = 8px
1.6 圆角规范（语义差异化 — 核心设计）

Plain Text

--radius-none: 0px       — 分割线
--radius-sm:   4px       — 标签/Tag
--radius-md:   8px       — 输入框/小按钮
--radius-lg:   12px      — 真人消息气泡/卡片
--radius-xl:   16px      — 模态框/大卡片
--radius-2xl:  20px      — 启动页主插画容器
--radius-full: 9999px    — 头像/系统胶囊/徽章

语义圆角映射（关键规则）：
AI队友消息气泡：右上18px + 其他三角4px = border-radius: 4px 18px 18px 18px
AI替身消息气泡：同上 + 右上角"🤖AI"徽章
真人消息(自己)：右上4px + 其他三角18px = border-radius: 18px 4px 18px 18px
真人消息(对方)：全12px统一 = border-radius: 12px
系统提示/Toast：全圆胶囊 = border-radius: 9999px
接管提示横幅：16px = border-radius: 16px
AI握手结果卡片：20px + 顶部品牌渐变边
头像：9999px全圆
1.7 暗色模式（Dark Mode）

Plain Text

默认值：Dark（契合"夜聊"+"AI未来感"）
自动跟随系统，可手动切换
品牌色不降饱和度，AI气泡渐变保持
避免纯黑：--n-0 Dark = #0A0A0C
阴影：Light 0 2px 8px rgba(0,0,0,0.06) / Dark 0 2px 8px rgba(0,0,0,0.4)
主题切换：200ms cubic-bezier(0.4, 0, 0.2, 1)
1.8 动效规范

Plain Text

缓动函数：
--ease-standard:    cubic-bezier(0.4, 0, 0.2, 1) — 默认通用
--ease-decelerate:  cubic-bezier(0, 0, 0.2, 1) — 入场
--ease-accelerate:  cubic-bezier(0.4, 0, 1, 1) — 退场
--ease-spring:      cubic-bezier(0.34, 1.56, 0.64, 1) — 弹性
--ease-emph:        cubic-bezier(0.2, 0, 0, 1) — 强调

关键动效时长：
微交互100-150ms / 组件出现200-300ms / 页面转场300-400ms
AI思考反馈800-1500ms / 破冰转场600-800ms / 握手动画1200ms
熔断揭示300ms / 危机熔断持续呼吸1600ms循环
1.9 图标系统（重要约束）

Plain Text

**图标生成方式：全部使用Figma原生图标，由Figma Make自动生成，不引用任何外部图标库。**
**禁止使用提示词中指定的任何特定图标名称（如"Lucide Icons"、"Material Icons"等），由Figma自行决定图标样式。**

图标规格要求：
描边：2px线性描边，圆角端点
尺寸：xs 12px / sm 16px / md 20px / lg 24px / xl 32px / 2xl 48px
可点击图标触控区 ≥ 44×44px
所有图标必须有 aria-label 描述
图标颜色跟随文字层级（--n-500默认 / --brand-500激活 / --n-900强调）
Figma中每个图标作为一个独立Component，支持尺寸和颜色Variant
1.10 导航栏规范

Plain Text

TopNav：iOS 44px / Android 56px，磨砂透明 backdrop-filter: blur(20px)，底部分割线1px --n-200
Bottom TabBar：iOS 56px（含安全区83px）/ Android 56px，图标24px，文字11px
激活色 --brand-500，未激活色 --n-500，未读徽章右上8px红点
Tab切换：激活时图标填充，未激活时线性，至少44×44px触控区
1.11 全局布局约束

Plain Text

所有页面：左右安全边距16px，顶部状态栏到内容40px（iOS）/ 24px（Android），底部Tab Bar到内容80px
按钮最小触控区：44×44pt
正文对比度 ≥ 4.5:1（WCAG AA），危机色配白字 ≥ 7:1（AAA）
支持系统级 Dynamic Type / Font Scale，正文最小14px
二、页面生成清单（按分类，共 ≈ 80 个页面/状态）
2.1 Onboarding（引导流程）— 8个页面
页面	关键设计要素
Splash	32px Bold标题"队友"居中，暖橙渐变背景，品牌logo，底部"AI原生社交"副标题
Login	手机号输入框 + 微信登录按钮，品牌色CTA"登录/注册"，底部隐私协议链接
Age Verification	日期选择器，提示"需年满18岁"，未成年人自动切换模式
AI Companion Intro	大标题"你好！我是你的AI队友"，暖橙渐变插图，CTA"开始聊聊" + "跳过"
AI Conversation Flow	聊天界面，AI队友消息气泡（暖橙渐变+异形圆角4/18/18/18），用户消息（品牌色实色+反向异形），底部输入框
Persona Reveal	灵魂画像卡片弹出，人格雷达图（品牌渐变维度线），摘要文字，CTA"确认"+"重新生成"
Persona Edit	可编辑标签列表，兴趣维度修正，每个维度带置信度指示
Match Unlocked	庆祝动画，文案"画像已就绪！"，CTA"去发现"+"稍后"
2.2 Chat（聊天）— 14个页面/状态
页面	关键设计要素
Chat List — Empty	空状态：大图标+"先和你的AI队友打个招呼吧"+"开始聊天"CTA
Chat List — Normal	AI队友入口（最顶部，渐变描边头像+"AI队友"标签），真人对话列表（头像+昵称+最后消息+时间+未读红点）
Chat List — Icebreak	破冰中对话带"🔥破冰中"角标，AI替身头像渐变描边
Chat Detail — AI Mode	顶栏AI队友头像+渐变描边+名称，AI消息气泡（暖橙渐变异形），用户消息（品牌色反向异形），底部输入框44px，输入框旁✨AI辅助按钮
Chat Detail — Icebreak Mode	顶栏对方头像+昵称，顶部"🔥AI替身破冰中（第N/3轮）"状态条，握手结果卡片（20px圆角+顶部渐变边），AI替身消息（渐变60%透明度+右上角"🤖AI"徽章），接管提示横幅（16px圆角，品牌色底，"⚡该你上场了"）
Chat Detail — Human Mode	顶栏对方头像+昵称+在线状态，真人消息气泡（自己品牌色/对方中性色），输入框激活，✨AI辅助按钮默认隐藏
Handshake Result Card	20px圆角卡片，顶部2px品牌渐变边，共同话题TOP3（带编号），对方画像摘要（50-100字自然语言），底部选择话题按钮
AI Avatar Message Bubble	渐变60%透明度背景，异形圆角4/18/18/18，右上角"🤖AI"徽章（8px圆角），下方小字"💡由AI替身模仿你的风格发出"（仅用户视角）
Takeover Banner	全宽横幅，16px圆角，品牌色底，闪电图标+"该你上场了"，大号CTA"接管对话"（全圆9999px+品牌渐变），第3轮后不可关闭
Circuit Breaker Modal	全屏弹窗，红色顶部条，警告图标"⚠️"，标题"对方已识别AI身份"，正文"对方正在使用AI破冰助手，真人即将接管"，两个CTA"等待真人接管"+"跳过AI，直聊"
Crisis Intervention	全屏红色覆盖，呼吸光晕循环1600ms，大号求助热线号码，CTA"联系热线"+"返回聊天"+"寻求专业帮助"
AI Assistant Menu	底部弹出面板，4个选项：话题推荐/情绪感知/话术润色/AI共创，每个带图标+说明
Message Recalled	气泡显示"已撤回"斜体灰色文字，AI撤回显示"AI队友已撤回"
Image Message	缩略图+加载进度，最大宽度75%，点击放大全屏
2.3 Discovery（发现/匹配）— 6个页面
页面	关键设计要素
Match Request	顶部搜索/筛选，匹配卡片大图+昵称+年龄，底部"喜欢"+"跳过"按钮
Match Card	全屏卡片，照片区，底部信息区：昵称+年龄+契合度百分比+一句话推荐，左滑跳过右滑喜欢
Match Result Explanation	三层可解释性卡片：L1一句话契合点，L2各维度得分（进度条），L3反事实说明
Match Success	双方头像交叠动画，庆祝粒子效果，"匹配成功！"大标题，跳转握手
Handshake Waiting	握手图标旋转360°（1200ms），"AI正在分析你们的契合点..."加载文字
Topic Selection	共同话题TOP3卡片列表，每张卡片可点击选择，双方选同一话题时提示"你们都想聊这个！"
2.4 Persona（人格画像）— 6个页面
页面	关键设计要素
Persona Overview	头像+昵称+人格摘要，雷达图（品牌渐变维度线+网格线--n-300），兴趣标签云
Personality Vector	128维向量可视化（雷达图），每维度置信度标注，颜色编码兴趣/性格/习惯
Timeline	人格演化时间线，垂直节点列表，每个节点：日期+变化描述+置信度变化，连接线--n-200
Memory Layers	五层记忆展示：工作记忆/短期记忆/长期记忆/情景记忆/语义记忆，每层可展开
Edit Persona	可编辑标签列表，增删改，AI推荐标签（虚线边框），保存按钮
AI Operation Log	时间倒序列表，每条：操作类型图标+时间+描述+详情展开，筛选按钮
2.5 Settings（设置）— 7个页面
页面	关键设计要素
Profile	头像（80px全圆）+昵称+个性签名+编辑按钮，列表项：AI设置/隐私/通知/外观/关于
AI Settings	开关列表：AI替身/画像公开/对话分析/AI辅助，每个带说明文字
Privacy	隐私设置：画像可见性（公开/仅好友/仅自己），数据收集范围，一键删除账号
Notifications	通知类型开关：消息/匹配/互动/系统，免打扰时段设置（22:00-08:00）
Appearance	Light/Dark/跟随系统三选一，实时预览缩略图
AI Operation Log	同4.4，设置入口版本
About	版本号，用户协议，隐私政策，开源许可
2.6 Feed（动态流）— 6个页面
页面	关键设计要素
Feed — AI Curated	顶部Toggle"推荐/最新"，推荐模式默认选中，动态卡片12px圆角，白色底，头像+昵称+时间+图文+点赞爱心+评论图标，无限滚动
Feed — Timeline	同布局，排序切换为时间序，标注"最新"
Feed — Empty	空状态：图标+"暂无动态，去发现新朋友吧"+去发现CTA
Post Create	底部弹出Modal，16px顶部圆角，文字输入区+图片选择网格（最多9张），字数统计，发布按钮
Post Detail	动态详情页，顶部原动态卡片，底部评论区列表，每条评论：头像+昵称+时间+内容，底部评论输入框
AI Co-Create	共创类型选择Modal（段子/表情包/小故事），AI生成预览区，编辑区域，底部标注"AI生成"或"人+AI共创"，发布到动态按钮
2.7 Profile（个人主页）— 5个页面
页面	关键设计要素
Profile — Own	头像80px全圆+渐变描边，昵称h2，个性签名body-sm，人格雷达图（品牌渐变），兴趣标签云（4px圆角标签，品牌色激活态），社交数据，分享按钮+编辑按钮
Profile — Others	同布局，受隐私约束，关系梯度徽章（密友绿/好友蓝/匹配者灰），共同话题数，发消息按钮
Soul Portrait	AI灵魂画像全屏页，雷达图居中放大，摘要文字自然语言50-100字，隐私标签"仅X可见"，"AI正在学习中..."标注（低置信度时）
Digital Identity Card	卡片式布局，16px圆角，画像摘要+兴趣标签+社交数据+AI分身状态，分享按钮
Profile Edit	编辑Modal，头像拍照/相册，昵称输入（实时敏感词检测），签名输入（≤100字），兴趣标签增删改，画像可见性选择
2.8 Memory Corridor（记忆回廊）— 4个页面
页面	关键设计要素
Memory — Timeline	好友头像+昵称+关系梯度徽章，搜索框36px，垂直时间线（节点圆点9999px+连接线--n-200 2px），每节点：日期+类型图标+AI摘要，间距24px，点击节点展开
Memory — Highlight Detail	里程碑卡片16px圆角+金色强调色，回顾文字，分享按钮，关键互动瞬间列表
Memory — Milestone Card	280px宽卡片横向滑动，16px间距，里程碑类型+AI回顾文字+日期，金色粒子光晕（milestone-sparkle动效）
Memory — Search	搜索结果列表，每条匹配节点高亮，标注"来自记忆回廊"，无结果时"未找到相关记忆"
2.9 Relationship Butler（关系管家）— 4个页面
页面	关键设计要素
Relationship — Detail	关系梯度徽章（密友绿/好友蓝/匹配者灰全圆9999px），环形进度条（关系分数0-100，品牌色），4维度线性进度条，提醒卡片（12px圆角+品牌色底），AI建议卡片列表
Relationship — Gradient	大号梯度徽章居中，渐变升级动效，4维度分解进度条，手动调整按钮
Relationship — Reminder	提醒卡片12px圆角，品牌色底，互动提醒内容，倒计时"3天后将提醒你"，"去聊天"按钮，关闭提醒开关
Relationship — Advice	AI建议卡片列表，12px圆角，每条：话题推荐/互动时机/关系深化路径，采纳/忽略按钮
2.10 Notifications（通知）— 3个页面
页面	关键设计要素
Notification Center	横向滚动Tag筛选栏：全部/消息/匹配/互动/系统（激活态品牌色），通知列表12px间距，未读项品牌色50%底色，红色小圆点--notification-dot，每条：类型图标+标题+正文+时间，"全部已读"按钮
Notification — Empty	空状态：图标+"暂无通知"
Notification — Settings	通知类型独立开关（消息/匹配/互动/系统），免打扰时段选择器，推送预览示例
2.11 Growth（增长）— 3个页面
页面	关键设计要素
Share Card — Portrait	分享卡片16px圆角，品牌渐变或白色底，灵魂画像摘要+兴趣标签+AI推荐语+邀请追踪码徽章（全圆，品牌色底），底部二维码
Share Card — Highlight	同布局，高光回顾内容，里程碑金强调色，匿名化处理
Invite — Landing	外部落地页，分享卡片内容展示，大号"下载队友APP"CTA，邀请码自动填充，应用商店链接
2.12 Critical Flows（关键流程）— 5个流程
流程	关键页面串联
AI Companion Onboarding	Splash → Login → Age Verification → AI Companion Intro → AI Conversation Flow(R1→R5→R10) → Persona Reveal → Persona Edit → Match Unlocked → Chat List
Match → Handshake → Icebreak → Takeover	Discovery Tab → Match Card → Match Success → Handshake Waiting → Handshake Result Card → Topic Selection → Chat Detail(Icebreak, R1→R3) → Takeover Banner → Chat Detail(Human)
AI Exposed → Circuit Breaker	Chat Detail(Icebreak) → Circuit Breaker Modal → 等待真人接管/跳过AI直聊 → Chat Detail(Human)
Crisis Intervention	任意Chat Detail → Crisis Intervention全屏覆盖 → 联系热线/返回/寻求帮助
Avatar Generation Failed → Fallback	AI替身3次生成失败 → 降级为纯握手模式 → 仅展示共同话题卡片
2.13 A11y Audit（无障碍审计）— 5个报告
报告	内容
Contrast Report	所有文字/背景组合对比度标注
Touch Target Report	所有交互元素触控区标注（≥44×44pt）
Screen Reader Script	所有元素朗读文本（如"AI队友说：[内容]，[时间]"）
Reduce Motion Variants	所有动效的减少动效版本
axe-core Report	自动化检测结果
三、全局组件规范
3.1 Button（按钮）

Plain Text

变体：Primary(44px,品牌色实色) / Primary-Gradient(44px,品牌渐变) / Secondary(44px,白底+品牌色边框) / Tertiary(44px,透明+品牌色文字) / Ghost(36px,透明+灰色文字) / Danger(44px,红色) / Crisis(48px,危机红) / Loading(44px,品牌色+旋转Spinner) / Disabled(44px,灰色)
尺寸：Large 52px / Medium 44px(默认) / Small 32px / Mini 24px
圆角：Primary/Secondary/Danger/Crisis 12px / Tertiary/Ghost 8px
FAB：右下角固定，52px圆形，品牌渐变背景
3.2 Input（输入框）

Plain Text

变体：Default(44px,白底+1px灰色边框) / Focused(44px,白底+2px品牌色边框) / Error(44px,白底+红色边框) / Disabled(44px,灰色底) / Chat(自适应44px,灰色底,无边框) / Search(36px,灰色底,无边框)
聊天输入框：底部固定，圆角12px顶部+4px底部
3.3 ChatBubble（聊天气泡 — 关键差异化）

Plain Text

AI队友消息：渐变色+异形圆角4/18/18/18 + 渐变描边头像，max-width 75%
AI替身消息：渐变60%透明度+异形圆角4/18/18/18 + 右上角🤖AI徽章，max-width 75%
真人消息(自己)：品牌色实色+反向异形18/4/18/18，max-width 75%
真人消息(对方)：中性色底+全12px圆角，max-width 75%
系统提示：全圆9999px胶囊，灰色底，auto宽度
接管提示横幅：16px圆角，品牌色底，闪电图标，100%宽度
握手结果卡片：20px圆角，白色底+顶部2px渐变边，100%宽度
3.4 其他核心组件

Plain Text

Avatar：默认/在线/离开/忙碌/离线，AI队友头像带渐变描边2px，全部9999px全圆
TopNav：iOS 44px / Android 56px，磨砂透明，返回图标24px+标题18px+操作图标24px
TabBar：iOS 56px（含安全区）/ Android 56px，4Tab（聊天/发现/画像/我的），图标24px+文字11px
Card：12px圆角，白色底，阴影
Modal：居中/底部抽屉(16px顶部圆角)/全屏
Toast：顶部/居中/底部，全圆9999px胶囊，停留3s
Tag：4px圆角/全圆9999px，默认/可关闭/可点击
Switch：默认/Disabled
Progress：线性/环形/分段，品牌色
Skeleton：文字/头像/卡片，流光扫过动效
EmptyState：图标+标题+描述+操作CTA
InterestTagCloud：标签云，4px圆角+4px间距，品牌色激活态
PersonalityChart：雷达图，品牌渐变维度线+网格线--n-300
TimelineNode：节点圆点9999px+连接线--n-200 2px，24px间距
MilestoneCard：16px圆角+金色强调色，280px宽
GradientBadge：全圆9999px，密友绿/好友蓝/匹配者灰三色渐变
ReminderCard：12px圆角，品牌色底
AdviceCard：12px圆角，白色底
NotificationItem：12px间距，未读项品牌色50%底色，红色小圆点
ShareCard：16px圆角，品牌渐变或白色底
InviteCodeBadge：全圆9999px，品牌色底
FeedCard：12px圆角，白色底，头像+昵称+时间+图文+点赞+评论
CoCreatePreview：12px圆角，品牌色底，AI标识标注
四、四Tab导航结构

Plain Text

Chat List Tab（默认）
  └── AI队友入口（顶部固定）
  └── 破冰中对话列表（🔥角标）
  └── 真人对话列表

Discovery Tab
  ├── 匹配候选（主视图）
  └── 动态流（子Tab切换）

Persona Tab
  ├── 个人主页（默认）
  ├── 记忆回廊（入口）
  └── 关系管家（入口）

Me Tab
  ├── 设置中心
  └── 通知中心（入口+红点）
五、品质要求
5.1 必须遵守的硬约束
AI消息和真人消息必须视觉可区分：AI用渐变色+异形圆角，真人用实色+统一圆角，不可混淆
所有页面必须同时生成Light和Dark双版本，Dark模式默认
所有交互元素触控区≥44×44pt
所有文字对比度≥4.5:1（正文）/≥3:1（大标题），危机色≥7:1
品牌色仅用于AI元素和主CTA，真人元素禁止使用品牌色
系统提示/Toast必须全圆9999px胶囊，禁止方角
所有页面左右安全边距16px
所有间距遵循4pt grid（4/8/12/16/20/24/32/40/48/64/80px）
所有圆角在6级体系内（4/8/12/16/20/9999px）
每个页面标注Figma Component名称，使用PascalCase命名
全部图标和Icon由Figma Make自行生成，不得使用任何外部图标库或提示词中指定的图标。Figma使用其内置图标能力自主决定每个图标的外观，仅需保证描边2px+圆角端点+可点击区域≥44px
所有页面必须同时兼容iOS和Android双平台：iOS以375×812px（iPhone 14 Pro）为基准，Android以360×800px为基准，两平台仅适配系统级差异（状态栏高度/安全区/导航栏/字体回落），视觉语言和Design Token保持一致
5.2 生成规范
每个页面作为独立的Figma Frame，iOS基准375×812px，Android基准360×800px
使用Auto Layout实现响应式布局
所有颜色使用Figma Variables绑定（与Design Tokens一一对应）
所有文字使用Text Styles绑定
组件使用Figma Components + Variants
每个页面包含：页面名称标签（左上角）、设备状态栏（顶部，iOS/Android各自原生样式）、底部安全区（iOS Safe Area / Android WindowInsets）
图标全部由Figma原生生成，Figma Components中每个图标作为独立Component，支持尺寸和颜色Variant
5.3 输出格式
请按以下顺序生成Figma页面：

Splash + Onboarding（8页）
Chat List + Chat Detail（14页）
Discovery + Match（6页）
Persona（6页）
Settings（7页）
Feed（6页）
Profile（5页）
Memory Corridor（4页）
Relationship Butler（4页）
Notifications（3页）
Growth（3页）
Critical Flows（5个流程的串联页面）
A11y Audit（5个报告页）
每个页面先生成Light模式，再生成Dark模式变体。使用Figma Component Properties实现Light/Dark切换。iOS和Android共享同一设计系统，仅状态栏、安全区、导航栏高度按平台适配。

六、页面总数统计

Plain Text

Onboarding:        8页 × 2模式 × 2平台 = 32
Chat:             14页 × 2模式 × 2平台 = 56
Discovery:         6页 × 2模式 × 2平台 = 24
Persona:           6页 × 2模式 × 2平台 = 24
Settings:          7页 × 2模式 × 2平台 = 28
Feed:              6页 × 2模式 × 2平台 = 24
Profile:           5页 × 2模式 × 2平台 = 20
Memory Corridor:   4页 × 2模式 × 2平台 = 16
Relationship:      4页 × 2模式 × 2平台 = 16
Notifications:     3页 × 2模式 × 2平台 = 12
Growth:            3页 × 2模式 × 2平台 = 12
Critical Flows:    5流程串联 ≈ 15页 × 2模式 = 30
A11y Audit:        5报告页
──────────────────────────────
总计：约 294 个页面/状态