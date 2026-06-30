import { StatusBar } from "../StatusBar";
import { Avatar } from "../Avatar";
import { ChevronRight, X, Check, Bell } from "lucide-react";

interface ScreenProps { isDark: boolean; }

const bg = (d: boolean) => (d ? "#0A0A0C" : "#F8F9FA");
const card = (d: boolean) => (d ? "#15151A" : "#FFFFFF");
const text = (d: boolean) => (d ? "#FFFFFF" : "#212529");
const sub = (d: boolean) => (d ? "#7C7C88" : "#868E96");
const border = (d: boolean) => (d ? "#2A2A33" : "#E9ECEF");

function CircularProgress({ value, size = 100, color, isDark }: { value: number; size?: number; color: string; isDark: boolean }) {
  const r = (size - 12) / 2;
  const circ = 2 * Math.PI * r;
  const stroke = circ * (1 - value / 100);
  return (
    <svg width={size} height={size} style={{ transform: "rotate(-90deg)" }}>
      <circle cx={size / 2} cy={size / 2} r={r} fill="none" stroke={isDark ? "#2A2A33" : "#E9ECEF"} strokeWidth={6} />
      <circle cx={size / 2} cy={size / 2} r={r} fill="none" stroke={color} strokeWidth={6} strokeDasharray={circ} strokeDashoffset={stroke} strokeLinecap="round" />
    </svg>
  );
}

export function RelationshipDetailScreen({ isDark }: ScreenProps) {
  const dims = [
    { label: "互动频率", value: 82, color: "var(--primary)" },
    { label: "情感深度", value: 74, color: "var(--brand-700)" },
    { label: "话题多样性", value: 68, color: "#2BD171" },
    { label: "相互了解", value: 90, color: "#4DABF7" },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>关系管家</span>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: 16 }}>
        {/* Header */}
        <div style={{ display: "flex", alignItems: "center", gap: 14, marginBottom: 20 }}>
          <Avatar name="小美" size={56} isDark={isDark} status="online" />
          <div style={{ flex: 1 }}>
            <div style={{ fontSize: 18, fontWeight: 700, color: text(isDark) }}>小美</div>
            <div style={{ display: "flex", gap: 8, marginTop: 4 }}>
              <div style={{ borderRadius: 9999, background: "linear-gradient(135deg, #1C7ED6, #6366F1)", padding: "3px 10px" }}>
                <span style={{ fontSize: 11, fontWeight: 600, color: "#FFFFFF" }}>好友</span>
              </div>
              <div style={{ borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "3px 10px" }}>
                <span style={{ fontSize: 11, color: sub(isDark) }}>认识 12 天</span>
              </div>
            </div>
          </div>
          <div style={{ position: "relative" }}>
            <CircularProgress value={78} size={80} color="var(--primary)" isDark={isDark} />
            <div style={{ position: "absolute", inset: 0, display: "flex", alignItems: "center", justifyContent: "center" }}>
              <div style={{ textAlign: "center" }}>
                <div style={{ fontSize: 18, fontWeight: 800, color: text(isDark) }}>78</div>
                <div style={{ fontSize: 9, color: sub(isDark) }}>关系分</div>
              </div>
            </div>
          </div>
        </div>

        {/* Dimensions */}
        <div style={{ borderRadius: 16, background: card(isDark), border: `1px solid ${border(isDark)}`, padding: 16, marginBottom: 16 }}>
          <div style={{ fontSize: 14, fontWeight: 600, color: text(isDark), marginBottom: 14 }}>关系维度</div>
          {dims.map((d) => (
            <div key={d.label} style={{ marginBottom: 12 }}>
              <div style={{ display: "flex", justifyContent: "space-between", marginBottom: 5 }}>
                <span style={{ fontSize: 13, color: text(isDark) }}>{d.label}</span>
                <span style={{ fontSize: 13, fontWeight: 600, color: d.color }}>{d.value}%</span>
              </div>
              <div style={{ height: 6, borderRadius: 3, background: isDark ? "#2A2A33" : "#E9ECEF" }}>
                <div style={{ width: `${d.value}%`, height: "100%", borderRadius: 3, background: d.color }} />
              </div>
            </div>
          ))}
        </div>

        {/* Reminder card */}
        <div style={{ borderRadius: 12, background: isDark ? "rgba(139,92,246,0.08)" : "rgba(139,92,246,0.05)", border: "1px solid rgba(139,92,246,0.2)", padding: "14px 16px", marginBottom: 12 }}>
          <div style={{ fontSize: 12, color: "var(--primary)", fontWeight: 600, marginBottom: 6 }}>📅 AI提醒</div>
          <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057" }}>距离你们上次聊天已过去 3 天，是时候打个招呼了！</div>
          <div style={{ fontSize: 12, color: sub(isDark), marginTop: 6 }}>上次互动：6月20日 · 聊了爬山计划</div>
          <div style={{ height: 36, borderRadius: 8, background: "var(--primary)", display: "flex", alignItems: "center", justifyContent: "center", marginTop: 10, cursor: "pointer" }}>
            <span style={{ fontSize: 13, fontWeight: 600, color: "#FFFFFF" }}>💬 去聊天</span>
          </div>
        </div>

        {/* AI advice */}
        <div style={{ borderRadius: 12, background: card(isDark), border: `1px solid ${border(isDark)}`, padding: 14 }}>
          <div style={{ fontSize: 13, fontWeight: 600, color: text(isDark), marginBottom: 10 }}>✨ AI关系建议</div>
          <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.6 }}>
            你们的「情感深度」分数相比上周有所提升。可以尝试分享一次你真实的脆弱时刻，这会大大加深你们的连接。
          </div>
        </div>
      </div>
    </div>
  );
}

export function RelationshipGradientScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>关系梯度</span>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: 16 }}>
        {/* Current gradient */}
        <div style={{ display: "flex", flexDirection: "column", alignItems: "center", marginBottom: 28 }}>
          <div style={{ width: 100, height: 40, borderRadius: 9999, background: "linear-gradient(135deg, #1C7ED6, #6366F1)", display: "flex", alignItems: "center", justifyContent: "center", boxShadow: "0 4px 16px rgba(28,126,214,0.4)", marginBottom: 10 }}>
            <span style={{ fontSize: 16, fontWeight: 700, color: "#FFFFFF" }}>好友</span>
          </div>
          <div style={{ fontSize: 13, color: sub(isDark) }}>当前梯度 · 获得于 2025-06-12</div>
        </div>

        {/* Gradient scale */}
        <div style={{ borderRadius: 16, background: card(isDark), border: `1px solid ${border(isDark)}`, padding: 20, marginBottom: 20 }}>
          <div style={{ fontSize: 14, fontWeight: 600, color: text(isDark), marginBottom: 16 }}>梯度升级路径</div>
          {[
            { level: "匹配者", gradient: "linear-gradient(135deg, #868E96, #495057)", desc: "刚认识，AI握手阶段", done: true },
            { level: "好友", gradient: "linear-gradient(135deg, #1C7ED6, #6366F1)", desc: "建立初步连接，关系分≥60", done: true, current: true },
            { level: "密友", gradient: "linear-gradient(135deg, #1FAA59, #0D9488)", desc: "深度了解，关系分≥85", done: false },
          ].map((g) => (
            <div key={g.level} style={{ display: "flex", alignItems: "center", gap: 14, marginBottom: 14 }}>
              <div style={{ width: 72, height: 28, borderRadius: 9999, background: g.gradient, display: "flex", alignItems: "center", justifyContent: "center", opacity: g.done ? 1 : 0.5 }}>
                <span style={{ fontSize: 12, fontWeight: 600, color: "#FFFFFF" }}>{g.level}</span>
              </div>
              <div style={{ flex: 1 }}>
                <div style={{ fontSize: 13, color: g.current ? "var(--primary)" : text(isDark), fontWeight: g.current ? 600 : 400 }}>
                  {g.level} {g.current && "← 当前"}
                </div>
                <div style={{ fontSize: 11, color: sub(isDark), marginTop: 1 }}>{g.desc}</div>
              </div>
              {g.done && <Check size={16} color="#2BD171" />}
            </div>
          ))}
        </div>

        {/* Progress to next */}
        <div style={{ borderRadius: 12, background: isDark ? "rgba(30,170,89,0.08)" : "rgba(30,170,89,0.05)", border: "1px solid rgba(30,170,89,0.2)", padding: 14 }}>
          <div style={{ fontSize: 12, color: "#2BD171", fontWeight: 600, marginBottom: 8 }}>🎯 到达「密友」还需要</div>
          <div style={{ height: 6, borderRadius: 3, background: isDark ? "#2A2A33" : "#E9ECEF", marginBottom: 8 }}>
            <div style={{ width: "78%", height: "100%", borderRadius: 3, background: "linear-gradient(90deg, #1FAA59, #0D9488)" }} />
          </div>
          <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057" }}>关系分 78/85 · 还差 7 分</div>
          <div style={{ fontSize: 12, color: sub(isDark), marginTop: 4 }}>💡 建议：分享一次真实的个人经历，预计+5分</div>
        </div>
      </div>
    </div>
  );
}

export function RelationshipReminderScreen({ isDark }: ScreenProps) {
  const reminders = [
    { name: "小美", days: 3, last: "爬山计划聊天", action: "打个招呼", urgent: true },
    { name: "阿杰", days: 7, last: "游戏对战", action: "约打游戏", urgent: false },
    { name: "晓雯", days: 1, last: "电影推荐", action: "看电影感受", urgent: false },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>互动提醒</span>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: 16 }}>
        {reminders.map((r) => (
          <div
            key={r.name}
            style={{
              borderRadius: 12, marginBottom: 12,
              background: r.urgent ? (isDark ? "rgba(139,92,246,0.08)" : "rgba(139,92,246,0.04)") : card(isDark),
              border: `${r.urgent ? 1.5 : 1}px solid ${r.urgent ? "rgba(139,92,246,0.3)" : border(isDark)}`,
              padding: 16,
            }}
          >
            <div style={{ display: "flex", alignItems: "center", gap: 12, marginBottom: 10 }}>
              <Avatar name={r.name} size={44} isDark={isDark} />
              <div style={{ flex: 1 }}>
                <div style={{ fontSize: 15, fontWeight: 600, color: text(isDark) }}>{r.name}</div>
                <div style={{ fontSize: 12, color: sub(isDark), marginTop: 2 }}>上次互动：{r.last}</div>
              </div>
              {r.urgent ? (
                <div style={{ borderRadius: 9999, background: "rgba(139,92,246,0.15)", padding: "3px 8px" }}>
                  <span style={{ fontSize: 11, color: "var(--primary)" }}>⚡ 该联系了</span>
                </div>
              ) : (
                <div style={{ borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "3px 8px" }}>
                  <span style={{ fontSize: 11, color: sub(isDark) }}>{r.days}天前</span>
                </div>
              )}
            </div>

            <div style={{ display: "flex", alignItems: "center", gap: 6, marginBottom: 12 }}>
              <Bell size={12} color={sub(isDark)} />
              <span style={{ fontSize: 12, color: sub(isDark) }}>{r.days}天后将再次提醒</span>
            </div>

            <div style={{ display: "flex", gap: 8 }}>
              <div style={{ flex: 1, height: 36, borderRadius: 9999, background: "var(--primary)", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
                <span style={{ fontSize: 13, fontWeight: 600, color: "#FFFFFF" }}>💬 {r.action}</span>
              </div>
              <div style={{ width: 36, height: 36, borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
                <X size={14} color={sub(isDark)} />
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function RelationshipAdviceScreen({ isDark }: ScreenProps) {
  const advices = [
    { type: "话题推荐", icon: "💡", title: "聊聊上次爬山的体验", desc: "小美喜欢分享户外故事，主动问一句「山顶风景怎么样」会很自然地打开话匣子", action: "采纳", dismiss: "忽略" },
    { type: "互动时机", icon: "⏰", title: "今晚20:00-22:00最佳", desc: "根据小美的在线规律，这个时间段她通常很活跃，回复率高达85%", action: "提醒我", dismiss: "知道了" },
    { type: "关系深化", icon: "🌱", title: "分享一件私密的小事", desc: "你们的「情感深度」还有提升空间。分享一件平时不会告诉很多人的小故事，会加深信任感", action: "采纳", dismiss: "忽略" },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>AI关系建议</span>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: 16 }}>
        {advices.map((a) => (
          <div key={a.title} style={{ borderRadius: 12, background: card(isDark), border: `1px solid ${border(isDark)}`, padding: 16, marginBottom: 12 }}>
            <div style={{ display: "flex", gap: 8, marginBottom: 10 }}>
              <div style={{ borderRadius: 4, background: isDark ? "rgba(139,92,246,0.12)" : "rgba(139,92,246,0.06)", padding: "2px 8px", display: "flex", gap: 4 }}>
                <span style={{ fontSize: 11 }}>{a.icon}</span>
                <span style={{ fontSize: 11, color: "var(--primary)" }}>{a.type}</span>
              </div>
            </div>
            <div style={{ fontSize: 14, fontWeight: 600, color: text(isDark), marginBottom: 8 }}>{a.title}</div>
            <div style={{ fontSize: 13, color: isDark ? "#A6A6B0" : "#495057", lineHeight: 1.6, marginBottom: 14 }}>{a.desc}</div>
            <div style={{ display: "flex", gap: 8 }}>
              <div style={{ flex: 2, height: 36, borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
                <span style={{ fontSize: 13, fontWeight: 600, color: "#FFFFFF" }}>✓ {a.action}</span>
              </div>
              <div style={{ flex: 1, height: 36, borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", border: `1px solid ${border(isDark)}`, display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
                <span style={{ fontSize: 13, color: sub(isDark) }}>{a.dismiss}</span>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
