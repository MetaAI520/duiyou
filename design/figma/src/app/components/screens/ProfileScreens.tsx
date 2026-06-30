import { StatusBar } from "../StatusBar";
import { Avatar } from "../Avatar";
import { Radar, RadarChart, PolarGrid, PolarAngleAxis, ResponsiveContainer } from "recharts";
import { Share2, Edit2, MessageCircle, ChevronRight, Camera, Lock } from "lucide-react";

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

function GradientBadge({ type, isDark }: { type: "close" | "friend" | "match"; isDark: boolean }) {
  const configs = {
    close: { label: "密友", gradient: "linear-gradient(135deg, #1FAA59 0%, #0D9488 100%)" },
    friend: { label: "好友", gradient: "linear-gradient(135deg, #1C7ED6 0%, #6366F1 100%)" },
    match: { label: "匹配者", gradient: "linear-gradient(135deg, #868E96 0%, #495057 100%)" },
  };
  const { label, gradient } = configs[type];
  return (
    <div style={{ borderRadius: 9999, background: gradient, padding: "4px 12px" }}>
      <span style={{ fontSize: 12, fontWeight: 600, color: "#FFFFFF" }}>{label}</span>
    </div>
  );
}

export function ProfileOwnScreen({ isDark }: ScreenProps) {
  const tags = ["游戏玩家", "策略思维", "重视陪伴", "户外探险", "独立电影", "竞技型", "夜型人", "社交活跃"];
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ flex: 1 }} />
        <span style={{ fontSize: 16, fontWeight: 600, color: text(isDark) }}>我的主页</span>
        <div style={{ flex: 1, display: "flex", justifyContent: "flex-end", gap: 14 }}>
          <Share2 size={20} color={isDark ? "#D8D8E0" : "#495057"} />
          <Edit2 size={20} color={isDark ? "#D8D8E0" : "#495057"} />
        </div>
      </div>

      <div style={{ flex: 1, overflowY: "auto" }}>
        <div style={{ padding: "28px 20px 20px", display: "flex", flexDirection: "column", alignItems: "center", gap: 12 }}>
          <Avatar name="Alex" size={88} isDark={isDark} />
          <div style={{ textAlign: "center" }}>
            <div style={{ fontSize: 22, fontWeight: 700, color: text(isDark) }}>Alex</div>
            <div style={{ fontSize: 14, color: sub(isDark), marginTop: 5 }}>探索型协作者 · 活跃于深夜</div>
          </div>
        </div>

        {/* Stats */}
        <div style={{ display: "flex", padding: "0 20px 20px", gap: 0 }}>
          {[{ num: "127", label: "互动" }, { num: "7", label: "好友" }, { num: "92%", label: "画像置信度" }].map(s => (
            <div key={s.label} style={{ flex: 1, textAlign: "center" }}>
              <div style={{ fontSize: 20, fontWeight: 700, color: text(isDark) }}>{s.num}</div>
              <div style={{ fontSize: 11, color: sub(isDark), marginTop: 2 }}>{s.label}</div>
            </div>
          ))}
        </div>

        {/* Radar */}
        <div style={{ margin: "0 16px 16px", borderRadius: 16, background: card(isDark), border: `1px solid ${border(isDark)}`, padding: 16 }}>
          <div style={{ fontSize: 13, fontWeight: 600, color: text(isDark), marginBottom: 10 }}>人格雷达图</div>
          <div style={{ height: 200 }}>
            <ResponsiveContainer width="100%" height="100%">
              <RadarChart data={radarData}>
                <PolarGrid stroke={isDark ? "#2A2A33" : "#DEE2E6"} />
                <PolarAngleAxis dataKey="subject" tick={{ fill: isDark ? "#7C7C88" : "#868E96", fontSize: 10 }} />
                <Radar dataKey="A" stroke="var(--primary)" fill="var(--primary)" fillOpacity={0.3} strokeWidth={2} />
              </RadarChart>
            </ResponsiveContainer>
          </div>
        </div>

        {/* Tags */}
        <div style={{ margin: "0 16px 24px" }}>
          <div style={{ fontSize: 13, fontWeight: 600, color: text(isDark), marginBottom: 10 }}>兴趣标签</div>
          <div style={{ display: "flex", flexWrap: "wrap", gap: 8 }}>
            {tags.map((tag, i) => (
              <div key={tag} style={{ borderRadius: 4, padding: "5px 12px", background: i < 3 ? (isDark ? "rgba(139,92,246,0.15)" : "rgba(139,92,246,0.08)") : (isDark ? "#1E1E25" : "#F1F3F5"), border: `1px solid ${i < 3 ? "rgba(139,92,246,0.3)" : border(isDark)}` }}>
                <span style={{ fontSize: 12, color: i < 3 ? "var(--primary)" : sub(isDark) }}>{tag}</span>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}

export function ProfileOthersScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 16, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>小美的主页</span>
        <Share2 size={20} color={isDark ? "#D8D8E0" : "#495057"} />
      </div>

      <div style={{ flex: 1, overflowY: "auto" }}>
        <div style={{ padding: "28px 20px 20px", display: "flex", flexDirection: "column", alignItems: "center", gap: 12 }}>
          <Avatar name="小美" size={88} isDark={isDark} />
          <div style={{ textAlign: "center" }}>
            <div style={{ fontSize: 22, fontWeight: 700, color: text(isDark) }}>小美</div>
            <div style={{ fontSize: 14, color: sub(isDark), marginTop: 4 }}>户外探险家 · 独立电影爱好者</div>
          </div>
          <GradientBadge type="friend" isDark={isDark} />
          <div style={{ borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "4px 12px" }}>
            <span style={{ fontSize: 12, color: sub(isDark) }}>3 个共同话题</span>
          </div>
        </div>

        <div style={{ padding: "0 16px 16px", display: "flex", gap: 12 }}>
          <div style={{ flex: 1, height: 44, borderRadius: 12, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", gap: 8, cursor: "pointer" }}>
            <MessageCircle size={18} color="#FFFFFF" />
            <span style={{ fontSize: 14, fontWeight: 600, color: "#FFFFFF" }}>发消息</span>
          </div>
          <div style={{ width: 44, height: 44, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
            <Share2 size={18} color={sub(isDark)} />
          </div>
        </div>

        <div style={{ margin: "0 16px 16px", borderRadius: 16, background: card(isDark), border: `1px solid ${border(isDark)}`, padding: 16 }}>
          <div style={{ display: "flex", alignItems: "center", gap: 8, marginBottom: 10 }}>
            <span style={{ fontSize: 13, fontWeight: 600, color: text(isDark) }}>AI画像摘要</span>
            <div style={{ borderRadius: 4, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "2px 8px" }}>
              <span style={{ fontSize: 10, color: sub(isDark) }}>好友可见</span>
            </div>
          </div>
          <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.6 }}>
            小美是一个充满活力的探索者，热爱户外运动和深度思考。她善于发现生活中的美好细节，并有着感染力极强的热情与开朗的性格。
          </div>
        </div>

        <div style={{ margin: "0 16px 16px" }}>
          <div style={{ fontSize: 13, fontWeight: 600, color: text(isDark), marginBottom: 10 }}>兴趣标签</div>
          <div style={{ display: "flex", flexWrap: "wrap", gap: 8 }}>
            {["户外探险", "爬山爱好者", "独立电影", "摄影", "咖啡控"].map((tag) => (
              <div key={tag} style={{ borderRadius: 4, padding: "5px 12px", background: isDark ? "#1E1E25" : "#F1F3F5", border: `1px solid ${border(isDark)}` }}>
                <span style={{ fontSize: 12, color: sub(isDark) }}>{tag}</span>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}

export function SoulPortraitScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>灵魂画像</span>
        <div style={{ borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "4px 10px" }}>
          <span style={{ fontSize: 11, color: sub(isDark) }}><Lock size={10} style={{ display: "inline" }} /> 仅好友可见</span>
        </div>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "16px" }}>
        {/* Large radar chart */}
        <div style={{ borderRadius: 20, background: isDark ? "rgba(139,92,246,0.06)" : "rgba(139,92,246,0.03)", border: "1px solid rgba(139,92,246,0.15)", padding: 20, marginBottom: 16 }}>
          <div style={{ height: 260 }}>
            <ResponsiveContainer width="100%" height="100%">
              <RadarChart data={radarData}>
                <PolarGrid stroke={isDark ? "#2A2A33" : "#DEE2E6"} />
                <PolarAngleAxis dataKey="subject" tick={{ fill: isDark ? "#D8D8E0" : "#495057", fontSize: 12 }} />
                <Radar dataKey="A" stroke="var(--primary)" fill="url(#soulGrad)" fillOpacity={0.45} strokeWidth={2.5} />
                <defs>
                  <linearGradient id="soulGrad" x1="0" y1="0" x2="1" y2="1">
                    <stop offset="0%" stopColor="var(--primary)" />
                    <stop offset="100%" stopColor="var(--brand-700)" />
                  </linearGradient>
                </defs>
              </RadarChart>
            </ResponsiveContainer>
          </div>
          <div style={{ textAlign: "center", marginTop: 8 }}>
            <div style={{ fontSize: 18, fontWeight: 800, color: text(isDark) }}>探索型协作者</div>
            <div style={{ fontSize: 12, color: sub(isDark), marginTop: 4 }}>AI置信度 92% · 已更新 128 维度</div>
          </div>
        </div>

        {/* Summary */}
        <div style={{ borderRadius: 16, background: card(isDark), border: `1px solid ${border(isDark)}`, padding: 16, marginBottom: 16 }}>
          <div style={{ fontSize: 13, fontWeight: 600, color: "var(--primary)", marginBottom: 8 }}>✨ AI灵魂描述</div>
          <div style={{ fontSize: 14, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.7 }}>
            你是一个在竞争中寻找陪伴、在探索中发现意义的人。游戏和爬山对你来说不只是消遣，而是一种感受生命密度的方式。你重视真实的连接，讨厌表演性的社交，倾向于与少数几个人建立深度关系而非广泛的浅层社交。
          </div>
        </div>

        <div style={{ borderRadius: 12, background: isDark ? "rgba(255,251,130,0.08)" : "rgba(245,197,60,0.08)", border: "1px solid rgba(245,197,60,0.2)", padding: "10px 14px" }}>
          <span style={{ fontSize: 12, color: isDark ? "#F5C842" : "#D4A017" }}>⚡ AI正在学习中：「职业压力应对方式」维度置信度仅38%，持续聊天可帮助完善</span>
        </div>
      </div>
    </div>
  );
}

export function DigitalIdentityCardScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", padding: "0 24px" }}>
      <StatusBar isDark={isDark} />
      <div style={{ fontSize: 16, fontWeight: 600, color: text(isDark), marginBottom: 20 }}>我的数字身份卡</div>

      {/* Card */}
      <div style={{ width: "100%", borderRadius: 20, background: card(isDark), border: `1px solid ${border(isDark)}`, overflow: "hidden", boxShadow: isDark ? "0 8px 40px rgba(0,0,0,0.5)" : "0 8px 40px rgba(0,0,0,0.12)" }}>
        <div style={{ height: 4, background: "linear-gradient(90deg, var(--primary), var(--brand-700), #8B5CF6)" }} />
        <div style={{ padding: 20 }}>
          {/* Header */}
          <div style={{ display: "flex", alignItems: "center", gap: 14, marginBottom: 20 }}>
            <Avatar name="Alex" size={64} isDark={isDark} />
            <div>
              <div style={{ fontSize: 20, fontWeight: 700, color: text(isDark) }}>Alex</div>
              <div style={{ fontSize: 13, color: sub(isDark), marginTop: 2 }}>探索型协作者</div>
              <div style={{ borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "2px 8px", display: "inline-block", marginTop: 4 }}>
                <span style={{ fontSize: 10, color: "var(--primary)" }}>● AI分身已激活</span>
              </div>
            </div>
          </div>

          {/* Summary */}
          <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.6, marginBottom: 16 }}>
            游戏玩家 · 爬山爱好者 · 重视陪伴感的深度连接者
          </div>

          {/* Tags */}
          <div style={{ display: "flex", flexWrap: "wrap", gap: 6, marginBottom: 20 }}>
            {["游戏玩家", "策略思维", "重视陪伴", "户外探险", "竞技控"].map(t => (
              <div key={t} style={{ borderRadius: 4, background: isDark ? "rgba(139,92,246,0.12)" : "rgba(139,92,246,0.06)", border: "1px solid rgba(139,92,246,0.2)", padding: "3px 8px" }}>
                <span style={{ fontSize: 11, color: "var(--primary)" }}>{t}</span>
              </div>
            ))}
          </div>

          {/* Stats */}
          <div style={{ display: "flex", gap: 16, marginBottom: 20 }}>
            {[{ num: "127", label: "互动" }, { num: "7", label: "好友" }, { num: "3", label: "破冰中" }].map(s => (
              <div key={s.label} style={{ flex: 1, textAlign: "center", padding: "10px 0", borderRadius: 8, background: isDark ? "#1E1E25" : "#F1F3F5" }}>
                <div style={{ fontSize: 18, fontWeight: 700, color: text(isDark) }}>{s.num}</div>
                <div style={{ fontSize: 10, color: sub(isDark), marginTop: 2 }}>{s.label}</div>
              </div>
            ))}
          </div>

          {/* QR code placeholder */}
          <div style={{ display: "flex", justifyContent: "flex-end" }}>
            <div style={{ width: 56, height: 56, borderRadius: 8, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", justifyContent: "center" }}>
              <span style={{ fontSize: 24 }}>▦</span>
            </div>
          </div>
        </div>
      </div>

      <div style={{ marginTop: 20, display: "flex", gap: 12, width: "100%" }}>
        <div style={{ flex: 1, height: 44, borderRadius: 12, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", gap: 8, cursor: "pointer" }}>
          <Share2 size={16} color="#FFFFFF" />
          <span style={{ fontSize: 14, fontWeight: 600, color: "#FFFFFF" }}>分享身份卡</span>
        </div>
      </div>
    </div>
  );
}

export function ProfileEditScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: "rgba(0,0,0,0.5)", display: "flex", flexDirection: "column", justifyContent: "flex-end" }}>
      <StatusBar isDark={isDark} />
      <div style={{ flex: 1 }} />
      <div style={{ borderRadius: "20px 20px 0 0", background: isDark ? "#15151A" : "#FFFFFF", padding: "20px 20px 48px", maxHeight: "85%" }}>
        <div style={{ width: 36, height: 4, borderRadius: 2, background: isDark ? "#3A3A45" : "#DEE2E6", margin: "0 auto 20px" }} />
        <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: 24 }}>
          <span style={{ fontSize: 16, fontWeight: 700, color: text(isDark) }}>编辑个人资料</span>
          <div style={{ borderRadius: 8, background: "var(--primary)", padding: "6px 14px", cursor: "pointer" }}>
            <span style={{ fontSize: 14, fontWeight: 600, color: "#FFFFFF" }}>保存</span>
          </div>
        </div>

        {/* Avatar */}
        <div style={{ display: "flex", flexDirection: "column", alignItems: "center", gap: 8, marginBottom: 24 }}>
          <div style={{ position: "relative" }}>
            <Avatar name="Alex" size={80} isDark={isDark} />
            <div style={{ position: "absolute", bottom: 0, right: 0, width: 28, height: 28, borderRadius: 9999, background: "var(--primary)", display: "flex", alignItems: "center", justifyContent: "center" }}>
              <Camera size={14} color="#FFFFFF" />
            </div>
          </div>
          <span style={{ fontSize: 13, color: "var(--primary)" }}>更改头像</span>
        </div>

        {/* Fields */}
        {[
          { label: "昵称", value: "Alex", helper: "实时敏感词检测" },
          { label: "个性签名", value: "在游戏和爬山中寻找人生的意义 🎮🏔️", helper: "≤100字" },
        ].map(field => (
          <div key={field.label} style={{ marginBottom: 16 }}>
            <div style={{ fontSize: 13, color: sub(isDark), marginBottom: 6 }}>{field.label}</div>
            <div style={{ borderRadius: 10, background: isDark ? "#1E1E25" : "#F1F3F5", border: `1.5px solid rgba(139,92,246,0.4)`, padding: "12px 14px" }}>
              <div style={{ fontSize: 15, color: text(isDark) }}>{field.value}</div>
            </div>
            <div style={{ fontSize: 11, color: sub(isDark), marginTop: 4 }}>{field.helper}</div>
          </div>
        ))}

        {/* Visibility */}
        <div style={{ marginBottom: 16 }}>
          <div style={{ fontSize: 13, color: sub(isDark), marginBottom: 8 }}>画像可见性</div>
          <div style={{ display: "flex", gap: 8 }}>
            {["公开", "仅好友", "仅自己"].map((opt, i) => (
              <div
                key={opt}
                style={{
                  flex: 1, borderRadius: 8, padding: "8px 0", textAlign: "center",
                  background: i === 1 ? (isDark ? "rgba(139,92,246,0.15)" : "rgba(139,92,246,0.08)") : (isDark ? "#1E1E25" : "#F1F3F5"),
                  border: `${i === 1 ? 2 : 1}px solid ${i === 1 ? "var(--primary)" : border(isDark)}`,
                  cursor: "pointer",
                }}
              >
                <span style={{ fontSize: 12, color: i === 1 ? "var(--primary)" : sub(isDark), fontWeight: i === 1 ? 600 : 400 }}>{opt}</span>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
