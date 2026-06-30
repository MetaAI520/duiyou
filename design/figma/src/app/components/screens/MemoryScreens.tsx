import { StatusBar } from "../StatusBar";
import { Avatar } from "../Avatar";
import { Search, Star, Share2, ChevronRight } from "lucide-react";

interface ScreenProps { isDark: boolean; }

const bg = (d: boolean) => (d ? "#0A0A0C" : "#F8F9FA");
const card = (d: boolean) => (d ? "#15151A" : "#FFFFFF");
const text = (d: boolean) => (d ? "#FFFFFF" : "#212529");
const sub = (d: boolean) => (d ? "#7C7C88" : "#868E96");
const border = (d: boolean) => (d ? "#2A2A33" : "#E9ECEF");

export function MemoryTimelineScreen({ isDark }: ScreenProps) {
  const events = [
    { date: "2025-06-20", type: "重要对话", icon: "💬", summary: "和小美聊了爬山路线，相谈甚欢，确定了第一次见面计划", isMilestone: true },
    { date: "2025-06-15", type: "首次匹配", icon: "🤝", summary: "与小美完成AI握手，契合度87%，开启破冰流程" },
    { date: "2025-06-08", type: "游戏对战", icon: "🎮", summary: "和阿杰一起打了3小时《战棋传说》，赢了2局" },
    { date: "2025-05-30", type: "画像生成", icon: "🧬", summary: "完成首轮AI对话，人格画像构建完成，置信度92%" },
    { date: "2025-05-25", type: "好友互动", icon: "❤️", summary: "晓雯推荐了一部电影，我们都喜欢，约好一起看" },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 56, padding: "0 16px", display: "flex", flexDirection: "column", justifyContent: "center", borderBottom: `1px solid ${border(isDark)}` }}>
        <div style={{ display: "flex", alignItems: "center" }}>
          <Avatar name="小美" size={32} isDark={isDark} />
          <div style={{ flex: 1, marginLeft: 10 }}>
            <div style={{ fontSize: 15, fontWeight: 600, color: text(isDark) }}>与小美的记忆回廊</div>
          </div>
          <div style={{ borderRadius: 9999, background: "linear-gradient(135deg, #1C7ED6, #6366F1)", padding: "3px 10px" }}>
            <span style={{ fontSize: 11, fontWeight: 600, color: "#FFFFFF" }}>好友</span>
          </div>
          <Search size={20} color={isDark ? "#7C7C88" : "#868E96"} style={{ marginLeft: 12 }} />
        </div>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "16px 20px" }}>
        {events.map((e, i) => (
          <div key={e.date} style={{ display: "flex", gap: 14 }}>
            <div style={{ display: "flex", flexDirection: "column", alignItems: "center", width: 24 }}>
              <div style={{
                width: 16, height: 16, borderRadius: 9999,
                background: e.isMilestone ? "#D4A017" : (isDark ? "#3A3A45" : "#DEE2E6"),
                border: e.isMilestone ? "2px solid rgba(212,160,23,0.4)" : "none",
                flexShrink: 0,
              }} />
              {i < events.length - 1 && <div style={{ width: 2, flex: 1, background: isDark ? "#2A2A33" : "#E9ECEF", minHeight: 30 }} />}
            </div>
            <div style={{ flex: 1, paddingBottom: 20 }}>
              <div style={{ display: "flex", alignItems: "center", gap: 8, marginBottom: 6 }}>
                <div style={{ borderRadius: 4, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "2px 8px", display: "flex", alignItems: "center", gap: 4 }}>
                  <span style={{ fontSize: 12 }}>{e.icon}</span>
                  <span style={{ fontSize: 11, color: sub(isDark) }}>{e.type}</span>
                </div>
                {e.isMilestone && (
                  <div style={{ borderRadius: 4, background: "rgba(212,160,23,0.15)", padding: "2px 8px" }}>
                    <span style={{ fontSize: 10, color: isDark ? "#F5C842" : "#D4A017" }}>⭐ 里程碑</span>
                  </div>
                )}
              </div>
              <div style={{ fontSize: 12, color: sub(isDark), marginBottom: 4 }}>{e.date}</div>
              <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.5 }}>{e.summary}</div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function MemoryHighlightScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>里程碑详情</span>
        <Share2 size={20} color={isDark ? "#7C7C88" : "#868E96"} />
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: 16 }}>
        {/* Milestone card */}
        <div style={{ borderRadius: 16, background: card(isDark), border: `2px solid rgba(212,160,23,0.4)`, overflow: "hidden", marginBottom: 20, boxShadow: `0 4px 20px rgba(212,160,23,0.15)` }}>
          <div style={{ height: 4, background: `linear-gradient(90deg, #D4A017, #F5C842, #D4A017)` }} />
          <div style={{ padding: "20px 16px" }}>
            <div style={{ display: "flex", gap: 8, marginBottom: 12 }}>
              <div style={{ borderRadius: 9999, background: "rgba(212,160,23,0.15)", padding: "3px 10px" }}>
                <span style={{ fontSize: 11, color: isDark ? "#F5C842" : "#D4A017" }}>⭐ 里程碑</span>
              </div>
              <div style={{ borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "3px 10px" }}>
                <span style={{ fontSize: 11, color: sub(isDark) }}>2025年6月20日</span>
              </div>
            </div>
            <div style={{ fontSize: 18, fontWeight: 700, color: text(isDark), marginBottom: 10 }}>首次确定见面计划 🏔️</div>
            <div style={{ fontSize: 14, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.7, marginBottom: 16 }}>
              这一天，你和小美从AI破冰走向了真实的连接。你们聊了很久爬山路线，笑声越来越多，最后自然地约定了周末一起去妙峰山。这是你们关系中的一个重要时刻。
            </div>
            <div style={{ display: "flex", gap: 10 }}>
              <Avatar name="我" size={36} isDark={isDark} />
              <Avatar name="小美" size={36} isDark={isDark} />
              <div style={{ fontSize: 13, color: sub(isDark), alignSelf: "center", marginLeft: 4 }}>+ 共同里程碑</div>
            </div>
          </div>
        </div>

        {/* Key moments */}
        <div style={{ fontSize: 14, fontWeight: 600, color: text(isDark), marginBottom: 12 }}>关键互动瞬间</div>
        {[
          { time: "14:30", text: "小美说：「好啊！周末我们一起去爬山吧～」", highlight: true },
          { time: "14:32", text: "你分享了第一次爬山的故事，小美笑了很久" },
          { time: "14:45", text: "约定了集合时间和地点" },
          { time: "15:00", text: "结束对话前，小美说：「期待周末！」" },
        ].map((m) => (
          <div
            key={m.time}
            style={{
              padding: "10px 14px", borderRadius: 10, marginBottom: 8,
              background: m.highlight ? (isDark ? "rgba(212,160,23,0.1)" : "rgba(212,160,23,0.06)") : (isDark ? "#1E1E25" : "#F1F3F5"),
              border: m.highlight ? "1px solid rgba(212,160,23,0.25)" : `1px solid ${border(isDark)}`,
            }}
          >
            <div style={{ fontSize: 11, color: sub(isDark), marginBottom: 3 }}>{m.time}</div>
            <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057" }}>{m.text}</div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function MemoryMilestoneCardScreen({ isDark }: ScreenProps) {
  const milestones = [
    { date: "6月20日", type: "首次见面约定", emoji: "🤝", summary: "和小美约好了周末去妙峰山爬山", isGold: true },
    { date: "6月15日", type: "AI握手完成", emoji: "💫", summary: "87%契合度，开启破冰旅程", isGold: false },
    { date: "5月30日", type: "画像生成", emoji: "🧬", summary: "完成首次AI人格构建", isGold: false },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>里程碑回顾</span>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "16px 0 16px" }}>
        <div style={{ fontSize: 13, color: sub(isDark), padding: "0 16px 12px" }}>左右滑动浏览里程碑</div>

        {/* Horizontal scroll cards */}
        <div style={{ display: "flex", gap: 12, overflowX: "auto", padding: "0 16px 16px" }}>
          {milestones.map((m) => (
            <div
              key={m.type}
              style={{
                width: 280, minWidth: 280, borderRadius: 16,
                background: card(isDark),
                border: m.isGold ? `2px solid rgba(212,160,23,0.5)` : `1px solid ${border(isDark)}`,
                overflow: "hidden", flexShrink: 0,
                boxShadow: m.isGold ? "0 4px 20px rgba(212,160,23,0.2)" : (isDark ? "0 2px 12px rgba(0,0,0,0.3)" : "0 2px 12px rgba(0,0,0,0.06)"),
              }}
            >
              {m.isGold && <div style={{ height: 3, background: "linear-gradient(90deg, #D4A017, #F5C842, #D4A017)" }} />}
              <div style={{ padding: "16px 16px 20px" }}>
                <div style={{ display: "flex", alignItems: "center", gap: 8, marginBottom: 12 }}>
                  <span style={{ fontSize: 28 }}>{m.emoji}</span>
                  {m.isGold && (
                    <div style={{ borderRadius: 9999, background: "rgba(212,160,23,0.15)", padding: "3px 8px" }}>
                      <span style={{ fontSize: 10, color: isDark ? "#F5C842" : "#D4A017" }}>⭐ 里程碑</span>
                    </div>
                  )}
                </div>
                <div style={{ fontSize: 11, color: sub(isDark), marginBottom: 4 }}>{m.date}</div>
                <div style={{ fontSize: 16, fontWeight: 700, color: text(isDark), marginBottom: 8 }}>{m.type}</div>
                <div style={{ fontSize: 13, color: isDark ? "#A6A6B0" : "#495057", lineHeight: 1.5 }}>{m.summary}</div>

                {/* Sparkle particles (visual only) */}
                {m.isGold && (
                  <div style={{ display: "flex", gap: 4, marginTop: 16 }}>
                    {["✨", "⭐", "💫"].map(s => <span key={s} style={{ fontSize: 12 }}>{s}</span>)}
                  </div>
                )}
              </div>
            </div>
          ))}
        </div>

        {/* All milestones list */}
        <div style={{ padding: "0 16px" }}>
          <div style={{ fontSize: 14, fontWeight: 600, color: text(isDark), marginBottom: 12 }}>所有里程碑</div>
          {milestones.map((m) => (
            <div
              key={m.type}
              style={{
                display: "flex", alignItems: "center", gap: 12, padding: "12px 14px",
                borderRadius: 10, background: isDark ? "#1E1E25" : "#F1F3F5",
                marginBottom: 8, cursor: "pointer",
              }}
            >
              <span style={{ fontSize: 20 }}>{m.emoji}</span>
              <div style={{ flex: 1 }}>
                <div style={{ fontSize: 13, fontWeight: 600, color: text(isDark) }}>{m.type}</div>
                <div style={{ fontSize: 11, color: sub(isDark), marginTop: 1 }}>{m.date}</div>
              </div>
              {m.isGold && <Star size={14} color={isDark ? "#F5C842" : "#D4A017"} fill={isDark ? "#F5C842" : "#D4A017"} />}
              <ChevronRight size={14} color={sub(isDark)} />
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

export function MemorySearchScreen({ isDark }: ScreenProps) {
  const results = [
    { date: "2025-06-20", type: "重要对话", snippet: "...聊了爬山路线...确定了第一次见面...", match: "爬山" },
    { date: "2025-06-08", type: "游戏对战", snippet: "...一起打了3小时...赢了2局...", match: "爬山路线提到" },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 56, padding: "8px 16px", display: "flex", gap: 10, borderBottom: `1px solid ${border(isDark)}` }}>
        <div style={{ flex: 1, height: 40, borderRadius: 10, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", gap: 8, padding: "0 12px" }}>
          <Search size={16} color={isDark ? "#7C7C88" : "#868E96"} />
          <span style={{ fontSize: 15, color: isDark ? "#D8D8E0" : "#495057" }}>搜索记忆</span>
          <span style={{ fontSize: 13, color: sub(isDark), marginLeft: 4 }}>爬山</span>
        </div>
        <div style={{ height: 40, borderRadius: 10, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "0 12px", display: "flex", alignItems: "center", cursor: "pointer" }}>
          <span style={{ fontSize: 14, color: sub(isDark) }}>取消</span>
        </div>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "12px 16px" }}>
        <div style={{ fontSize: 12, color: sub(isDark), marginBottom: 12 }}>找到 2 条与「爬山」相关的记忆</div>

        {results.map((r) => (
          <div key={r.date} style={{ borderRadius: 12, background: card(isDark), border: `1px solid ${border(isDark)}`, padding: 14, marginBottom: 10, cursor: "pointer" }}>
            <div style={{ display: "flex", gap: 8, marginBottom: 8 }}>
              <div style={{ borderRadius: 4, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "2px 8px" }}>
                <span style={{ fontSize: 11, color: sub(isDark) }}>{r.type}</span>
              </div>
              <div style={{ borderRadius: 4, background: isDark ? "rgba(139,92,246,0.12)" : "rgba(139,92,246,0.08)", padding: "2px 8px" }}>
                <span style={{ fontSize: 11, color: "var(--primary)" }}>来自记忆回廊</span>
              </div>
            </div>
            <div style={{ fontSize: 11, color: sub(isDark), marginBottom: 4 }}>{r.date}</div>
            <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.5 }}>
              {r.snippet.split(r.match).map((part, i, arr) => (
                <span key={i}>
                  {part}
                  {i < arr.length - 1 && <span style={{ background: "rgba(139,92,246,0.3)", color: "var(--primary)", borderRadius: 2, padding: "0 2px" }}>{r.match}</span>}
                </span>
              ))}
            </div>
          </div>
        ))}

        <div style={{ textAlign: "center", padding: "20px 0" }}>
          <div style={{ fontSize: 13, color: sub(isDark) }}>未找到更多相关记忆</div>
        </div>
      </div>
    </div>
  );
}
