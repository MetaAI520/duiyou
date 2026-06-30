import { StatusBar } from "../StatusBar";
import { Avatar } from "../Avatar";
import { X, Heart, Star, Filter, ChevronRight, Zap } from "lucide-react";

interface ScreenProps { isDark: boolean; }

const bg = (d: boolean) => (d ? "#0A0A0C" : "#F8F9FA");
const card = (d: boolean) => (d ? "#15151A" : "#FFFFFF");
const text = (d: boolean) => (d ? "#FFFFFF" : "#212529");
const sub = (d: boolean) => (d ? "#7C7C88" : "#868E96");
const border = (d: boolean) => (d ? "#2A2A33" : "#E9ECEF");

export function MatchRequestScreen({ isDark }: ScreenProps) {
  const candidates = [
    { name: "小美", age: 24, match: 87, bio: "户外探险·独立电影·策略游戏", tags: ["爬山爱好者", "INTJ", "北京"] },
    { name: "晴晴", age: 22, match: 76, bio: "钢琴·摄影·咖啡控", tags: ["艺术生", "INFP", "上海"] },
    { name: "雨涵", age: 25, match: 72, bio: "运动达人·旅行控·美食博主", tags: ["ENFJ", "广州"] },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 20, fontWeight: 700, color: text(isDark), flex: 1 }}>发现</span>
        <div style={{ display: "flex", alignItems: "center", gap: 4, borderRadius: 8, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "6px 12px", cursor: "pointer" }}>
          <Filter size={14} color={isDark ? "#D8D8E0" : "#495057"} />
          <span style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057" }}>筛选</span>
        </div>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "12px 16px" }}>
        {candidates.map((c) => (
          <div
            key={c.name}
            style={{
              borderRadius: 16, background: card(isDark),
              border: `1px solid ${border(isDark)}`,
              marginBottom: 16, overflow: "hidden",
              boxShadow: isDark ? "0 2px 12px rgba(0,0,0,0.3)" : "0 2px 12px rgba(0,0,0,0.06)",
            }}
          >
            {/* Photo area */}
            <div style={{ height: 200, background: `linear-gradient(135deg, ${["var(--primary)","#1FAA59","#1C7ED6"][candidates.indexOf(c)]}40, ${["var(--brand-700)","#0D9488","#6366F1"][candidates.indexOf(c)]}40)`, display: "flex", alignItems: "center", justifyContent: "center", position: "relative" }}>
              <Avatar name={c.name} size={80} isDark={isDark} />
              <div style={{ position: "absolute", top: 12, right: 12, borderRadius: 9999, background: "rgba(0,0,0,0.5)", padding: "4px 10px" }}>
                <span style={{ fontSize: 13, fontWeight: 700, color: "#FFFFFF" }}>💫 {c.match}%</span>
              </div>
            </div>

            {/* Info */}
            <div style={{ padding: 16 }}>
              <div style={{ display: "flex", alignItems: "center", gap: 10, marginBottom: 8 }}>
                <span style={{ fontSize: 18, fontWeight: 700, color: text(isDark) }}>{c.name}</span>
                <span style={{ fontSize: 16, color: sub(isDark) }}>{c.age}</span>
              </div>
              <div style={{ fontSize: 13, color: sub(isDark), marginBottom: 10 }}>{c.bio}</div>
              <div style={{ display: "flex", flexWrap: "wrap", gap: 6, marginBottom: 14 }}>
                {c.tags.map(t => (
                  <div key={t} style={{ borderRadius: 4, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "3px 8px" }}>
                    <span style={{ fontSize: 11, color: sub(isDark) }}>{t}</span>
                  </div>
                ))}
              </div>

              <div style={{ display: "flex", gap: 12 }}>
                <div style={{ flex: 1, height: 44, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", justifyContent: "center", gap: 8, cursor: "pointer" }}>
                  <X size={18} color="#E03131" />
                  <span style={{ fontSize: 14, color: isDark ? "#D8D8E0" : "#495057" }}>跳过</span>
                </div>
                <div style={{ flex: 1, height: 44, borderRadius: 12, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", gap: 8, cursor: "pointer" }}>
                  <Heart size={18} color="#FFFFFF" />
                  <span style={{ fontSize: 14, fontWeight: 600, color: "#FFFFFF" }}>喜欢</span>
                </div>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function MatchCardScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: "#000000", display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={true} />

      {/* Full-screen card */}
      <div style={{ flex: 1, position: "relative", overflow: "hidden" }}>
        {/* Photo background */}
        <div style={{ position: "absolute", inset: 0, background: "linear-gradient(160deg, var(--primary)20, var(--brand-700)15, #6366F110)", display: "flex", alignItems: "center", justifyContent: "center" }}>
          <Avatar name="小美" size={200} isDark={true} />
        </div>

        {/* Gradient overlay */}
        <div style={{ position: "absolute", bottom: 0, left: 0, right: 0, height: 300, background: "linear-gradient(transparent, rgba(0,0,0,0.9))" }} />

        {/* Top chips */}
        <div style={{ position: "absolute", top: 16, left: 16, display: "flex", gap: 8 }}>
          <div style={{ borderRadius: 9999, background: "rgba(0,0,0,0.5)", backdropFilter: "blur(8px)", padding: "5px 12px" }}>
            <span style={{ fontSize: 13, color: "#FFFFFF" }}>北京</span>
          </div>
          <div style={{ borderRadius: 9999, background: "rgba(139,92,246,0.8)", padding: "5px 12px" }}>
            <span style={{ fontSize: 13, fontWeight: 600, color: "#FFFFFF" }}>💫 87% 契合</span>
          </div>
        </div>

        {/* Info overlay */}
        <div style={{ position: "absolute", bottom: 100, left: 0, right: 0, padding: "0 20px" }}>
          <div style={{ fontSize: 28, fontWeight: 800, color: "#FFFFFF", marginBottom: 4 }}>小美, 24</div>
          <div style={{ fontSize: 14, color: "rgba(255,255,255,0.8)", marginBottom: 12 }}>户外探险 · 独立电影 · 策略游戏</div>
          <div style={{ borderRadius: 12, background: "rgba(255,255,255,0.1)", backdropFilter: "blur(12px)", padding: "10px 14px" }}>
            <span style={{ fontSize: 13, color: "rgba(255,255,255,0.9)" }}>🎯 你们都喜欢户外徒步，都是策略游戏爱好者</span>
          </div>
          <div style={{ display: "flex", flexWrap: "wrap", gap: 6, marginTop: 10 }}>
            {["爬山爱好者", "INTJ", "独立电影"].map(t => (
              <div key={t} style={{ borderRadius: 9999, background: "rgba(255,255,255,0.15)", border: "1px solid rgba(255,255,255,0.3)", padding: "4px 10px" }}>
                <span style={{ fontSize: 11, color: "rgba(255,255,255,0.9)" }}>{t}</span>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Action buttons */}
      <div style={{ height: 100, display: "flex", alignItems: "center", justifyContent: "center", gap: 24, background: "#000000", paddingBottom: 20 }}>
        <div style={{ width: 56, height: 56, borderRadius: 9999, background: "#1E1E25", border: "1px solid #3A3A45", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
          <X size={24} color="#E03131" />
        </div>
        <div style={{ width: 68, height: 68, borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer", boxShadow: "0 6px 20px rgba(139,92,246,0.5)" }}>
          <Heart size={28} color="#FFFFFF" fill="#FFFFFF" />
        </div>
        <div style={{ width: 56, height: 56, borderRadius: 9999, background: "#1E1E25", border: "1px solid #3A3A45", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
          <Star size={24} color="#FBB040" />
        </div>
      </div>
    </div>
  );
}

export function MatchResultExplanationScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>为什么推荐小美</span>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "16px" }}>
        {/* L1: One-line reason */}
        <div style={{ borderRadius: 16, background: "linear-gradient(135deg, rgba(139,92,246,0.12), rgba(124,58,237,0.08))", border: "1px solid rgba(139,92,246,0.2)", padding: 16, marginBottom: 16 }}>
          <div style={{ fontSize: 12, color: "var(--primary)", fontWeight: 600, marginBottom: 6 }}>L1 · 核心契合点</div>
          <div style={{ fontSize: 16, fontWeight: 700, color: text(isDark), lineHeight: 1.5 }}>
            你们都是「在户外找自由，在游戏里找对手」的人，重视陪伴又享受挑战。
          </div>
        </div>

        {/* L2: Dimension scores */}
        <div style={{ borderRadius: 16, background: card(isDark), border: `1px solid ${border(isDark)}`, padding: 16, marginBottom: 16 }}>
          <div style={{ fontSize: 12, color: sub(isDark), fontWeight: 600, marginBottom: 12 }}>L2 · 各维度得分</div>
          {[
            { label: "兴趣重叠", score: 92, color: "var(--primary)" },
            { label: "性格互补", score: 85, color: "#2BD171" },
            { label: "生活方式", score: 78, color: "#4DABF7" },
            { label: "价值观", score: 82, color: "#FBB040" },
            { label: "沟通风格", score: 88, color: "var(--brand-700)" },
          ].map((d) => (
            <div key={d.label} style={{ marginBottom: 12 }}>
              <div style={{ display: "flex", justifyContent: "space-between", marginBottom: 4 }}>
                <span style={{ fontSize: 13, color: text(isDark) }}>{d.label}</span>
                <span style={{ fontSize: 13, fontWeight: 600, color: d.color }}>{d.score}%</span>
              </div>
              <div style={{ height: 6, borderRadius: 3, background: isDark ? "#2A2A33" : "#E9ECEF" }}>
                <div style={{ width: `${d.score}%`, height: "100%", borderRadius: 3, background: d.color, transition: "width 0.5s" }} />
              </div>
            </div>
          ))}
        </div>

        {/* L3: Counterfactual */}
        <div style={{ borderRadius: 16, background: card(isDark), border: `1px solid ${border(isDark)}`, padding: 16 }}>
          <div style={{ fontSize: 12, color: sub(isDark), fontWeight: 600, marginBottom: 12 }}>L3 · 反事实说明</div>
          <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.7 }}>
            如果你更内向（不喜欢团队游戏），契合度会降至约 <span style={{ fontWeight: 600, color: "var(--primary)" }}>62%</span>。<br/><br/>
            如果你对户外不感兴趣，「兴趣重叠」维度会从92%降至 <span style={{ fontWeight: 600, color: "#FBB040" }}>45%</span>，整体契合度约 <span style={{ fontWeight: 600, color: "#FBB040" }}>71%</span>。<br/><br/>
            <span style={{ color: "#2BD171" }}>✓ 你们最强的共同点：都喜欢有挑战性的陪伴型活动</span>
          </div>
        </div>
      </div>
    </div>
  );
}

export function MatchSuccessScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: isDark ? "#0A0A0C" : "var(--brand-50)", display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", overflow: "hidden", position: "relative" }}>
      <StatusBar isDark={isDark} />
      {/* Particles */}
      {[...Array(20)].map((_, i) => (
        <div
          key={i}
          style={{
            position: "absolute",
            width: 8,
            height: 8,
            borderRadius: 9999,
            background: ["var(--primary)", "var(--brand-700)", "#2BD171", "#4DABF7", "#FBB040", "#8B5CF6"][i % 6],
            top: `${Math.random() * 100}%`,
            left: `${Math.random() * 100}%`,
            opacity: 0.7,
          }}
        />
      ))}

      <div style={{ position: "relative", zIndex: 1, display: "flex", flexDirection: "column", alignItems: "center", gap: 28, padding: "0 32px" }}>
        {/* Overlapping avatars */}
        <div style={{ display: "flex", alignItems: "center" }}>
          <Avatar name="我" size={80} isDark={isDark} />
          <div style={{ width: 40, height: 40, borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", zIndex: 1, margin: "0 -8px", boxShadow: "0 4px 16px rgba(139,92,246,0.5)" }}>
            <Heart size={20} color="#FFFFFF" fill="#FFFFFF" />
          </div>
          <Avatar name="小美" size={80} isDark={isDark} />
        </div>

        <div style={{ textAlign: "center" }}>
          <div style={{ fontSize: 32, fontWeight: 800, color: text(isDark), letterSpacing: -0.8 }}>匹配成功！🎉</div>
          <div style={{ fontSize: 15, color: sub(isDark), marginTop: 8 }}>你和小美互相喜欢，开始破冰吧</div>
        </div>

        <div style={{ borderRadius: 16, background: isDark ? "#1E1E25" : "#FFFFFF", border: `1px solid ${border(isDark)}`, padding: 16, width: "100%" }}>
          <div style={{ fontSize: 13, color: "var(--primary)", fontWeight: 600, marginBottom: 6 }}>💫 契合度 87%</div>
          <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.6 }}>
            你们共同热爱户外探险和策略游戏，有很多共同话题等着你们探索！
          </div>
        </div>

        <div style={{ width: "100%", display: "flex", flexDirection: "column", gap: 12 }}>
          <div style={{ height: 52, borderRadius: 12, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer", boxShadow: "0 6px 20px rgba(139,92,246,0.4)" }}>
            <Zap size={18} color="#FFFFFF" />
            <span style={{ fontSize: 16, fontWeight: 700, color: "#FFFFFF", marginLeft: 8 }}>开始AI破冰</span>
          </div>
          <div style={{ height: 44, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
            <span style={{ fontSize: 14, color: isDark ? "#D8D8E0" : "#495057" }}>稍后再说</span>
          </div>
        </div>
      </div>
    </div>
  );
}

export function HandshakeWaitingScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center" }}>
      <StatusBar isDark={isDark} />
      <div style={{ flex: 1, display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", gap: 32, padding: "0 32px" }}>
        {/* Animated ring */}
        <div style={{ position: "relative", width: 140, height: 140 }}>
          <div style={{ position: "absolute", inset: 0, borderRadius: 9999, border: "2px solid rgba(139,92,246,0.2)", animation: "spin 2s linear infinite" }} />
          <div style={{ position: "absolute", inset: 8, borderRadius: 9999, border: "2px dashed rgba(124,58,237,0.2)", animation: "spin 3s linear infinite reverse" }} />
          <div style={{
            position: "absolute", inset: 0, borderRadius: 9999,
            background: "linear-gradient(135deg, rgba(139,92,246,0.08), rgba(124,58,237,0.08))",
            display: "flex", alignItems: "center", justifyContent: "center",
          }}>
            <span style={{ fontSize: 52 }}>🤝</span>
          </div>
        </div>

        <div style={{ textAlign: "center" }}>
          <div style={{ fontSize: 20, fontWeight: 700, color: text(isDark) }}>AI正在分析你们的契合点...</div>
          <div style={{ fontSize: 14, color: sub(isDark), marginTop: 8 }}>对比128维人格向量，生成握手报告</div>
        </div>

        {/* Analysis steps */}
        <div style={{ width: "100%", borderRadius: 16, background: isDark ? "#1E1E25" : "#F1F3F5", padding: 16 }}>
          {[
            { label: "兴趣维度对比", done: true },
            { label: "性格互补分析", done: true },
            { label: "生活节奏匹配", done: true },
            { label: "生成共同话题", done: false },
          ].map((step) => (
            <div key={step.label} style={{ display: "flex", alignItems: "center", gap: 12, padding: "8px 0" }}>
              <div style={{
                width: 20, height: 20, borderRadius: 9999,
                background: step.done ? "#2BD171" : (isDark ? "#2A2A33" : "#E9ECEF"),
                display: "flex", alignItems: "center", justifyContent: "center",
              }}>
                {step.done ? <span style={{ fontSize: 11, color: "#FFFFFF" }}>✓</span> : <div style={{ width: 8, height: 8, borderRadius: 9999, background: "var(--primary)" }} />}
              </div>
              <span style={{ fontSize: 13, color: step.done ? text(isDark) : sub(isDark) }}>{step.label}</span>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

export function TopicSelectionScreen({ isDark }: ScreenProps) {
  const topics = [
    { title: "户外徒步与自然探索", emoji: "🏔️", both: true, note: "你们都提到了爬山" },
    { title: "策略游戏对战", emoji: "🎮", both: true, note: "都是竞技型玩家" },
    { title: "独立电影推荐", emoji: "🎬", both: false, note: "你更感兴趣" },
    { title: "美食探店", emoji: "🍜", both: false, note: "她更感兴趣" },
    { title: "深夜宅家时光", emoji: "🌙", both: false, note: "共同习惯" },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 56, padding: "0 16px", display: "flex", flexDirection: "column", justifyContent: "center", borderBottom: `1px solid ${border(isDark)}` }}>
        <div style={{ fontSize: 18, fontWeight: 700, color: text(isDark) }}>选择开场话题</div>
        <div style={{ fontSize: 12, color: sub(isDark), marginTop: 2 }}>选一个你最想聊的话题来开启对话</div>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "12px 16px" }}>
        {topics.map((t) => (
          <div
            key={t.title}
            style={{
              borderRadius: 12,
              background: t.both ? (isDark ? "rgba(139,92,246,0.06)" : "rgba(139,92,246,0.03)") : card(isDark),
              border: t.both ? "1.5px solid rgba(139,92,246,0.4)" : `1px solid ${border(isDark)}`,
              padding: "14px 16px", marginBottom: 10,
              cursor: "pointer",
            }}
          >
            <div style={{ display: "flex", alignItems: "center", gap: 12 }}>
              <span style={{ fontSize: 28 }}>{t.emoji}</span>
              <div style={{ flex: 1 }}>
                <div style={{ fontSize: 14, fontWeight: 600, color: text(isDark) }}>{t.title}</div>
                <div style={{ fontSize: 12, color: t.both ? "var(--primary)" : sub(isDark), marginTop: 2 }}>
                  {t.both ? "✨ " : ""}{t.note}
                </div>
              </div>
              {t.both && (
                <div style={{ borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", padding: "3px 8px" }}>
                  <span style={{ fontSize: 10, fontWeight: 700, color: "#FFFFFF" }}>双方共鸣</span>
                </div>
              )}
            </div>
          </div>
        ))}

        {/* Both selected same topic banner */}
        <div style={{ borderRadius: 12, background: isDark ? "rgba(30,170,89,0.12)" : "rgba(30,170,89,0.08)", border: "1px solid rgba(30,170,89,0.25)", padding: "12px 16px", marginBottom: 10 }}>
          <div style={{ fontSize: 13, color: "#2BD171" }}>🎉 你们都想聊「户外徒步与自然探索」！</div>
        </div>
      </div>

      <div style={{ padding: "12px 16px 40px" }}>
        <div style={{ height: 52, borderRadius: 12, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
          <span style={{ fontSize: 16, fontWeight: 600, color: "#FFFFFF" }}>用这个话题开始破冰 🔥</span>
        </div>
      </div>
    </div>
  );
}
