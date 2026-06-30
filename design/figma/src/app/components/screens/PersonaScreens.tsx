import { StatusBar } from "../StatusBar";
import { Avatar } from "../Avatar";
import { Radar, RadarChart, PolarGrid, PolarAngleAxis, ResponsiveContainer } from "recharts";
import { ChevronRight, Plus, Minus } from "lucide-react";

interface ScreenProps { isDark: boolean; }

const bg = (d: boolean) => (d ? "#0A0A0C" : "#F8F9FA");
const card = (d: boolean) => (d ? "#15151A" : "#FFFFFF");
const text = (d: boolean) => (d ? "#FFFFFF" : "#212529");
const sub = (d: boolean) => (d ? "#7C7C88" : "#868E96");
const border = (d: boolean) => (d ? "#2A2A33" : "#E9ECEF");

const radarData = [
  { subject: "开放性", A: 82 }, { subject: "外向性", A: 71 },
  { subject: "协作性", A: 88 }, { subject: "严谨性", A: 65 },
  { subject: "稳定性", A: 74 }, { subject: "创造力", A: 79 },
];

export function PersonaOverviewScreen({ isDark }: ScreenProps) {
  const tags = ["游戏玩家", "策略思维", "重视陪伴", "户外探险", "独立电影", "竞技型", "夜型人", "社交活跃"];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 18, fontWeight: 700, color: text(isDark), flex: 1 }}>我的画像</span>
        <ChevronRight size={20} color={isDark ? "#7C7C88" : "#868E96"} />
      </div>

      <div style={{ flex: 1, overflowY: "auto" }}>
        {/* Profile header */}
        <div style={{ padding: "24px 20px 16px", display: "flex", flexDirection: "column", alignItems: "center", gap: 12 }}>
          <Avatar name="Alex" size={80} isDark={isDark} />
          <div style={{ textAlign: "center" }}>
            <div style={{ fontSize: 20, fontWeight: 700, color: text(isDark) }}>Alex</div>
            <div style={{ fontSize: 13, color: sub(isDark), marginTop: 4 }}>探索型协作者 · 画像置信度 92%</div>
          </div>
        </div>

        {/* Radar chart */}
        <div style={{ margin: "0 16px 16px", borderRadius: 16, background: card(isDark), border: `1px solid ${border(isDark)}`, padding: 16 }}>
          <div style={{ fontSize: 14, fontWeight: 600, color: text(isDark), marginBottom: 12 }}>人格雷达图</div>
          <div style={{ height: 220 }}>
            <ResponsiveContainer width="100%" height="100%">
              <RadarChart data={radarData}>
                <PolarGrid stroke={isDark ? "#2A2A33" : "#DEE2E6"} />
                <PolarAngleAxis dataKey="subject" tick={{ fill: isDark ? "#7C7C88" : "#868E96", fontSize: 11 }} />
                <Radar name="画像" dataKey="A" stroke="var(--primary)" fill="url(#radarGrad)" fillOpacity={0.4} strokeWidth={2} />
                <defs>
                  <linearGradient id="radarGrad" x1="0" y1="0" x2="1" y2="1">
                    <stop offset="0%" stopColor="var(--primary)" />
                    <stop offset="100%" stopColor="var(--brand-700)" />
                  </linearGradient>
                </defs>
              </RadarChart>
            </ResponsiveContainer>
          </div>
        </div>

        {/* Tags */}
        <div style={{ margin: "0 16px 16px", borderRadius: 16, background: card(isDark), border: `1px solid ${border(isDark)}`, padding: 16 }}>
          <div style={{ fontSize: 14, fontWeight: 600, color: text(isDark), marginBottom: 12 }}>兴趣标签云</div>
          <div style={{ display: "flex", flexWrap: "wrap", gap: 8 }}>
            {tags.map((tag, i) => (
              <div
                key={tag}
                style={{
                  borderRadius: 4, padding: "5px 12px",
                  background: i < 3 ? (isDark ? "rgba(139,92,246,0.15)" : "rgba(139,92,246,0.08)") : (isDark ? "#1E1E25" : "#F1F3F5"),
                  border: `1px solid ${i < 3 ? "rgba(139,92,246,0.3)" : border(isDark)}`,
                }}
              >
                <span style={{ fontSize: 12, color: i < 3 ? "var(--primary)" : sub(isDark) }}>{tag}</span>
              </div>
            ))}
          </div>
        </div>

        {/* AI summary */}
        <div style={{ margin: "0 16px 24px", borderRadius: 16, background: isDark ? "rgba(139,92,246,0.06)" : "rgba(139,92,246,0.03)", border: "1px solid rgba(139,92,246,0.15)", padding: 16 }}>
          <div style={{ fontSize: 12, color: "var(--primary)", fontWeight: 600, marginBottom: 8 }}>✨ AI画像摘要</div>
          <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.7 }}>
            你是一个充满好奇心、重视陪伴感的探索者。在竞争中找到协作的乐趣，追求有深度的真实连接。你的思维灵活而直觉敏锐，善于在复杂局面中找到最优路径。
          </div>
        </div>
      </div>
    </div>
  );
}

export function PersonalityVectorScreen({ isDark }: ScreenProps) {
  const vectors = [
    { dim: "兴趣·游戏", val: 88, conf: "高", color: "var(--primary)" },
    { dim: "性格·外向", val: 71, conf: "中", color: "var(--brand-700)" },
    { dim: "价值·协作", val: 85, conf: "高", color: "#2BD171" },
    { dim: "习惯·夜型", val: 78, conf: "高", color: "#4DABF7" },
    { dim: "情感·稳定", val: 74, conf: "中", color: "#FBB040" },
    { dim: "认知·分析", val: 82, conf: "高", color: "#8B5CF6" },
    { dim: "社交·领导", val: 65, conf: "中", color: "#EC4899" },
    { dim: "创意·开放", val: 79, conf: "高", color: "#06B6D4" },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>人格向量（128维）</span>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: 16 }}>
        <div style={{ borderRadius: 12, background: isDark ? "rgba(139,92,246,0.08)" : "rgba(139,92,246,0.04)", border: "1px solid rgba(139,92,246,0.2)", padding: "10px 14px", marginBottom: 16 }}>
          <span style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057" }}>✨ 展示前8维，总计128维向量已构建完成。AI置信度整体 <span style={{ fontWeight: 700, color: "var(--primary)" }}>92%</span></span>
        </div>

        {/* Radar */}
        <div style={{ borderRadius: 16, background: card(isDark), border: `1px solid ${border(isDark)}`, padding: 16, marginBottom: 16 }}>
          <div style={{ height: 200 }}>
            <ResponsiveContainer width="100%" height="100%">
              <RadarChart data={radarData}>
                <PolarGrid stroke={isDark ? "#2A2A33" : "#DEE2E6"} />
                <PolarAngleAxis dataKey="subject" tick={{ fill: isDark ? "#7C7C88" : "#868E96", fontSize: 10 }} />
                <Radar dataKey="A" stroke="var(--primary)" fill="var(--primary)" fillOpacity={0.25} strokeWidth={2} />
              </RadarChart>
            </ResponsiveContainer>
          </div>
        </div>

        {/* Dimension bars */}
        {vectors.map((v) => (
          <div key={v.dim} style={{ marginBottom: 14 }}>
            <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: 6 }}>
              <span style={{ fontSize: 13, color: text(isDark) }}>{v.dim}</span>
              <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
                <div style={{ borderRadius: 4, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "2px 7px" }}>
                  <span style={{ fontSize: 10, color: sub(isDark) }}>置信度 {v.conf}</span>
                </div>
                <span style={{ fontSize: 13, fontWeight: 700, color: v.color, width: 28, textAlign: "right" }}>{v.val}</span>
              </div>
            </div>
            <div style={{ height: 6, borderRadius: 3, background: isDark ? "#2A2A33" : "#E9ECEF" }}>
              <div style={{ width: `${v.val}%`, height: "100%", borderRadius: 3, background: v.color }} />
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function PersonaTimelineScreen({ isDark }: ScreenProps) {
  const events = [
    { date: "2025-06-20", type: "画像更新", desc: "发现新维度：「深夜活跃型」置信度+12%", conf: "+12%" },
    { date: "2025-06-15", type: "对话分析", desc: "与小美的交流揭示「户外探险」维度强化", conf: "+8%" },
    { date: "2025-06-08", type: "匹配事件", desc: "成功匹配3位高度契合用户，提升「协作性」", conf: "+5%" },
    { date: "2025-05-30", type: "画像初始化", desc: "完成10轮AI对话，基础画像构建完成", conf: "" },
    { date: "2025-05-20", type: "注册", desc: "加入队友，开始构建你的AI人格画像", conf: "" },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>人格演化时间线</span>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "16px 20px" }}>
        {events.map((e, i) => (
          <div key={e.date} style={{ display: "flex", gap: 14, marginBottom: 0 }}>
            {/* Timeline line */}
            <div style={{ display: "flex", flexDirection: "column", alignItems: "center", width: 20 }}>
              <div style={{ width: 12, height: 12, borderRadius: 9999, background: i === 0 ? "var(--primary)" : (isDark ? "#3A3A45" : "#DEE2E6"), border: `2px solid ${i === 0 ? "rgba(139,92,246,0.4)" : "transparent"}`, flexShrink: 0 }} />
              {i < events.length - 1 && <div style={{ width: 2, flex: 1, background: isDark ? "#2A2A33" : "#E9ECEF", minHeight: 40 }} />}
            </div>

            {/* Content */}
            <div style={{ flex: 1, paddingBottom: 24 }}>
              <div style={{ display: "flex", alignItems: "center", gap: 8, marginBottom: 6 }}>
                <div style={{ borderRadius: 4, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "2px 8px" }}>
                  <span style={{ fontSize: 11, color: sub(isDark) }}>{e.type}</span>
                </div>
                {e.conf && (
                  <div style={{ borderRadius: 4, background: isDark ? "rgba(43,209,113,0.15)" : "rgba(43,209,113,0.1)", padding: "2px 8px" }}>
                    <span style={{ fontSize: 11, color: "#2BD171" }}>{e.conf}</span>
                  </div>
                )}
              </div>
              <div style={{ fontSize: 12, color: sub(isDark), marginBottom: 4 }}>{e.date}</div>
              <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.5 }}>{e.desc}</div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function MemoryLayersScreen({ isDark }: ScreenProps) {
  const layers = [
    { name: "工作记忆", emoji: "⚡", desc: "当前对话上下文（约24小时）", count: 3, color: "var(--primary)", open: true },
    { name: "短期记忆", emoji: "🔥", desc: "近2周的互动摘要", count: 12, color: "#FBB040", open: true },
    { name: "长期记忆", emoji: "💎", desc: "稳定的人格特征与偏好", count: 47, color: "#2BD171", open: false },
    { name: "情景记忆", emoji: "🎬", desc: "重要时刻的情感印记", count: 8, color: "#4DABF7", open: false },
    { name: "语义记忆", emoji: "🌐", desc: "关于你的世界观与价值体系", count: 23, color: "#8B5CF6", open: false },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>记忆层级系统</span>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: 16 }}>
        {layers.map((layer) => (
          <div key={layer.name} style={{ borderRadius: 12, background: card(isDark), border: `1px solid ${border(isDark)}`, marginBottom: 10, overflow: "hidden" }}>
            <div style={{ display: "flex", alignItems: "center", padding: "14px 16px", gap: 12 }}>
              <div style={{ width: 40, height: 40, borderRadius: 10, background: `${layer.color}20`, display: "flex", alignItems: "center", justifyContent: "center" }}>
                <span style={{ fontSize: 20 }}>{layer.emoji}</span>
              </div>
              <div style={{ flex: 1 }}>
                <div style={{ fontSize: 14, fontWeight: 600, color: text(isDark) }}>{layer.name}</div>
                <div style={{ fontSize: 12, color: sub(isDark), marginTop: 2 }}>{layer.desc}</div>
              </div>
              <div style={{ borderRadius: 9999, background: `${layer.color}20`, padding: "4px 10px" }}>
                <span style={{ fontSize: 12, fontWeight: 600, color: layer.color }}>{layer.count}</span>
              </div>
              <ChevronRight size={16} color={sub(isDark)} style={{ transform: layer.open ? "rotate(90deg)" : "none" }} />
            </div>
            {layer.open && (
              <div style={{ padding: "0 16px 14px", borderTop: `1px solid ${border(isDark)}`, paddingTop: 12 }}>
                {layer.name === "工作记忆" ? (
                  ["当前：和小美讨论爬山路线", "今日AI辅助了2次对话", "情绪分析：积极 +74%"].map(item => (
                    <div key={item} style={{ fontSize: 12, color: sub(isDark), padding: "4px 0", borderBottom: `1px solid ${isDark ? "rgba(42,42,51,0.5)" : "rgba(233,236,239,0.5)"}` }}>{item}</div>
                  ))
                ) : (
                  ["上周与3位新用户建立连接", "户外话题互动频率增加50%", "睡眠规律：00:30-08:00平均"].map(item => (
                    <div key={item} style={{ fontSize: 12, color: sub(isDark), padding: "4px 0", borderBottom: `1px solid ${isDark ? "rgba(42,42,51,0.5)" : "rgba(233,236,239,0.5)"}` }}>{item}</div>
                  ))
                )}
              </div>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}

export function EditPersonaScreen({ isDark }: ScreenProps) {
  const sections = [
    { label: "兴趣爱好", tags: [{ t: "游戏玩家", on: true }, { t: "MOBA", on: true }, { t: "电影迷", on: false }, { t: "户外运动", on: true }] },
    { label: "性格特征", tags: [{ t: "策略思维", on: true }, { t: "重视陪伴", on: true }, { t: "内向", on: false }, { t: "竞技控", on: true }] },
    { label: "生活方式", tags: [{ t: "夜型人", on: true }, { t: "居家控", on: false }, { t: "周末探索", on: true }] },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>编辑画像</span>
        <div style={{ borderRadius: 8, background: "var(--primary)", padding: "6px 14px", cursor: "pointer" }}>
          <span style={{ fontSize: 14, fontWeight: 600, color: "#FFFFFF" }}>保存</span>
        </div>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: 16 }}>
        {sections.map((sec) => (
          <div key={sec.label} style={{ marginBottom: 24 }}>
            <div style={{ fontSize: 14, fontWeight: 600, color: text(isDark), marginBottom: 12 }}>{sec.label}</div>
            <div style={{ display: "flex", flexWrap: "wrap", gap: 8 }}>
              {sec.tags.map(({ t, on }) => (
                <div
                  key={t}
                  style={{
                    borderRadius: 4, padding: "6px 12px", cursor: "pointer",
                    background: on ? (isDark ? "rgba(139,92,246,0.15)" : "rgba(139,92,246,0.08)") : "transparent",
                    border: `1.5px solid ${on ? "var(--primary)" : (isDark ? "#3A3A45" : "#DEE2E6")}`,
                    display: "flex", alignItems: "center", gap: 6,
                  }}
                >
                  {on ? <Minus size={12} color="var(--primary)" /> : <Plus size={12} color={sub(isDark)} />}
                  <span style={{ fontSize: 13, color: on ? "var(--primary)" : sub(isDark) }}>{t}</span>
                </div>
              ))}
              <div style={{ borderRadius: 4, border: `1.5px dashed ${isDark ? "#3A3A45" : "#DEE2E6"}`, padding: "6px 12px", cursor: "pointer" }}>
                <span style={{ fontSize: 13, color: sub(isDark) }}>+ 添加</span>
              </div>
            </div>
          </div>
        ))}

        <div style={{ borderRadius: 12, background: isDark ? "rgba(139,92,246,0.08)" : "rgba(139,92,246,0.04)", border: "1px solid rgba(139,92,246,0.2)", padding: 16 }}>
          <div style={{ fontSize: 12, color: "var(--primary)", fontWeight: 600, marginBottom: 10 }}>✨ AI推荐标签（根据你的对话行为）</div>
          <div style={{ display: "flex", flexWrap: "wrap", gap: 8 }}>
            {["深夜聊天者", "团队领导者", "分析型决策"].map(tag => (
              <div key={tag} style={{ borderRadius: 4, border: "1.5px dashed rgba(139,92,246,0.4)", padding: "5px 10px", cursor: "pointer" }}>
                <span style={{ fontSize: 12, color: "rgba(139,92,246,0.8)" }}>+ {tag}</span>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}

export function AIOperationLogScreen({ isDark }: ScreenProps) {
  const logs = [
    { type: "画像更新", icon: "🧬", time: "2分钟前", desc: "更新「外向性」维度 +3%，基于今日对话分析" },
    { type: "匹配计算", icon: "🔍", time: "1小时前", desc: "为你计算了37个候选人的契合度分数" },
    { type: "AI辅助", icon: "✨", time: "3小时前", desc: "帮你润色了1条消息「你平时爬山频率...」" },
    { type: "情绪感知", icon: "🧠", time: "昨天", desc: "检测到小美对话中「期待感」情绪上升，已记录" },
    { type: "破冰对话", icon: "🤖", time: "昨天", desc: "AI替身代发2条破冰消息，对话进展顺利" },
    { type: "记忆归档", icon: "💾", time: "3天前", desc: "将与晓雯的「爬山计划」对话归档至情景记忆" },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>AI操作日志</span>
        <div style={{ borderRadius: 8, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "5px 10px", cursor: "pointer" }}>
          <span style={{ fontSize: 12, color: sub(isDark) }}>筛选</span>
        </div>
      </div>

      <div style={{ flex: 1, overflowY: "auto" }}>
        {logs.map((log, i) => (
          <div
            key={i}
            style={{
              display: "flex", gap: 12, padding: "14px 16px",
              borderBottom: `1px solid ${isDark ? "rgba(42,42,51,0.4)" : "rgba(233,236,239,0.4)"}`,
            }}
          >
            <div style={{ width: 36, height: 36, borderRadius: 10, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", justifyContent: "center", flexShrink: 0 }}>
              <span style={{ fontSize: 18 }}>{log.icon}</span>
            </div>
            <div style={{ flex: 1 }}>
              <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: 4 }}>
                <div style={{ borderRadius: 4, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "2px 8px" }}>
                  <span style={{ fontSize: 11, color: "var(--primary)" }}>{log.type}</span>
                </div>
                <span style={{ fontSize: 11, color: sub(isDark) }}>{log.time}</span>
              </div>
              <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.5 }}>{log.desc}</div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
