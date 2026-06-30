import { StatusBar } from "../StatusBar";
import { Avatar } from "../Avatar";
import { Share2, Download } from "lucide-react";

interface ScreenProps { isDark: boolean; }

const bg = (d: boolean) => (d ? "#0A0A0C" : "#F8F9FA");
const card = (d: boolean) => (d ? "#15151A" : "#FFFFFF");
const text = (d: boolean) => (d ? "#FFFFFF" : "#212529");
const sub = (d: boolean) => (d ? "#7C7C88" : "#868E96");
const border = (d: boolean) => (d ? "#2A2A33" : "#E9ECEF");

export function ShareCardPortraitScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>分享我的画像</span>
      </div>

      <div style={{ flex: 1, display: "flex", flexDirection: "column", alignItems: "center", padding: "24px 24px 32px", overflowY: "auto" }}>
        {/* Share card */}
        <div
          style={{
            width: "100%", maxWidth: 320, borderRadius: 20,
            background: "linear-gradient(135deg, var(--primary) 0%, var(--brand-700) 60%, #8B5CF6 100%)",
            padding: 2, boxShadow: "0 12px 40px rgba(139,92,246,0.4)",
          }}
        >
          <div style={{ borderRadius: 18, background: isDark ? "#0A0A0C" : "#FFFFFF", padding: 20 }}>
            {/* Header */}
            <div style={{ display: "flex", alignItems: "center", gap: 12, marginBottom: 16 }}>
              <Avatar name="Alex" size={56} isDark={isDark} />
              <div>
                <div style={{ fontSize: 18, fontWeight: 700, color: text(isDark) }}>Alex</div>
                <div style={{ display: "flex", alignItems: "center", gap: 6, marginTop: 3 }}>
                  <div style={{ width: 6, height: 6, borderRadius: 9999, background: "var(--primary)" }} />
                  <span style={{ fontSize: 12, color: sub(isDark) }}>探索型协作者</span>
                </div>
              </div>
            </div>

            {/* AI summary */}
            <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.6, marginBottom: 16, padding: "10px 12px", borderRadius: 10, background: isDark ? "#1E1E25" : "#F8F9FA" }}>
              「在竞争中寻找陪伴，在探索中发现意义。游戏玩家与爬山爱好者，重视深度连接。」
            </div>

            {/* Tags */}
            <div style={{ display: "flex", flexWrap: "wrap", gap: 6, marginBottom: 16 }}>
              {["游戏玩家", "户外探险", "重视陪伴", "策略思维", "深夜活跃"].map(t => (
                <div key={t} style={{ borderRadius: 4, background: isDark ? "rgba(139,92,246,0.15)" : "rgba(139,92,246,0.08)", border: "1px solid rgba(139,92,246,0.25)", padding: "3px 8px" }}>
                  <span style={{ fontSize: 11, color: "var(--primary)" }}>{t}</span>
                </div>
              ))}
            </div>

            {/* Invite code + QR */}
            <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", padding: "12px 14px", borderRadius: 10, background: isDark ? "#1E1E25" : "#F1F3F5" }}>
              <div>
                <div style={{ fontSize: 11, color: sub(isDark), marginBottom: 3 }}>📎 邀请码</div>
                <div style={{ borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", padding: "4px 12px", display: "inline-block" }}>
                  <span style={{ fontSize: 14, fontWeight: 700, color: "#FFFFFF", letterSpacing: 1 }}>ALEX8888</span>
                </div>
              </div>
              <div style={{ width: 52, height: 52, borderRadius: 8, background: isDark ? "#2A2A33" : "#E9ECEF", display: "flex", alignItems: "center", justifyContent: "center" }}>
                <span style={{ fontSize: 24 }}>▦</span>
              </div>
            </div>

            {/* Branding */}
            <div style={{ textAlign: "center", marginTop: 14 }}>
              <span style={{ fontSize: 13, fontWeight: 700, color: isDark ? "#D8D8E0" : "#495057" }}>🤝 队友 duiyou</span>
              <div style={{ fontSize: 10, color: sub(isDark), marginTop: 2 }}>AI原生社交</div>
            </div>
          </div>
        </div>

        {/* Actions */}
        <div style={{ width: "100%", marginTop: 24, display: "flex", flexDirection: "column", gap: 12 }}>
          <div style={{ height: 52, borderRadius: 12, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", gap: 10, cursor: "pointer" }}>
            <Share2 size={18} color="#FFFFFF" />
            <span style={{ fontSize: 15, fontWeight: 600, color: "#FFFFFF" }}>分享到社交媒体</span>
          </div>
          <div style={{ height: 44, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", border: `1px solid ${border(isDark)}`, display: "flex", alignItems: "center", justifyContent: "center", gap: 10, cursor: "pointer" }}>
            <Download size={16} color={sub(isDark)} />
            <span style={{ fontSize: 14, color: sub(isDark) }}>保存为图片</span>
          </div>
        </div>
      </div>
    </div>
  );
}

export function ShareCardHighlightScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>分享高光时刻</span>
      </div>

      <div style={{ flex: 1, display: "flex", flexDirection: "column", alignItems: "center", padding: "24px 24px 32px", overflowY: "auto" }}>
        {/* Highlight card */}
        <div
          style={{
            width: "100%", maxWidth: 320, borderRadius: 20,
            border: "2px solid rgba(212,160,23,0.5)",
            background: isDark ? "#15151A" : "#FFFFFF",
            overflow: "hidden",
            boxShadow: "0 12px 40px rgba(212,160,23,0.2)",
          }}
        >
          <div style={{ height: 4, background: "linear-gradient(90deg, #D4A017, #F5C842, #FBB040)" }} />
          <div style={{ padding: 20 }}>
            {/* Milestone badge */}
            <div style={{ display: "flex", gap: 8, marginBottom: 16 }}>
              <div style={{ borderRadius: 9999, background: "rgba(212,160,23,0.15)", padding: "4px 12px" }}>
                <span style={{ fontSize: 12, fontWeight: 600, color: isDark ? "#F5C842" : "#D4A017" }}>⭐ 里程碑回顾</span>
              </div>
            </div>

            <div style={{ fontSize: 16, fontWeight: 700, color: text(isDark), marginBottom: 10 }}>首次和朋友约定见面 🏔️</div>
            <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.7, marginBottom: 16 }}>
              这一刻，AI牵线搭桥的故事走向了真实的线下见面。真实连接，从「一起爬山」开始。
            </div>

            {/* Anonymized detail */}
            <div style={{ padding: "10px 12px", borderRadius: 8, background: isDark ? "#1E1E25" : "#F8F9FA", marginBottom: 16 }}>
              <div style={{ fontSize: 11, color: sub(isDark), marginBottom: 3 }}>📅 2025年6月20日</div>
              <div style={{ fontSize: 12, color: isDark ? "#A6A6B0" : "#495057" }}>与「某位朋友」的第 1 个里程碑</div>
            </div>

            {/* Stats */}
            <div style={{ display: "flex", gap: 8 }}>
              {[{ num: "12天", label: "认识时间" }, { num: "87%", label: "契合度" }, { num: "3", label: "共同话题" }].map(s => (
                <div key={s.label} style={{ flex: 1, textAlign: "center", padding: "8px 4px", borderRadius: 8, background: isDark ? "#1E1E25" : "#F1F3F5" }}>
                  <div style={{ fontSize: 14, fontWeight: 700, color: isDark ? "#F5C842" : "#D4A017" }}>{s.num}</div>
                  <div style={{ fontSize: 10, color: sub(isDark), marginTop: 1 }}>{s.label}</div>
                </div>
              ))}
            </div>

            <div style={{ textAlign: "center", marginTop: 16 }}>
              <span style={{ fontSize: 12, fontWeight: 600, color: isDark ? "#7C7C88" : "#ADB5BD" }}>🤝 队友 duiyou · 匿名分享</span>
            </div>
          </div>
        </div>

        <div style={{ width: "100%", marginTop: 24, display: "flex", flexDirection: "column", gap: 12 }}>
          <div style={{ height: 52, borderRadius: 12, background: "linear-gradient(90deg, #D4A017, #F5C842)", display: "flex", alignItems: "center", justifyContent: "center", gap: 10, cursor: "pointer" }}>
            <Share2 size={18} color="#FFFFFF" />
            <span style={{ fontSize: 15, fontWeight: 600, color: "#FFFFFF" }}>分享高光卡</span>
          </div>
          <div style={{ height: 44, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
            <span style={{ fontSize: 14, color: sub(isDark) }}>保存为图片</span>
          </div>
        </div>
      </div>
    </div>
  );
}

export function InviteLandingScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: isDark ? "#0A0A0C" : "var(--brand-50)", display: "flex", flexDirection: "column", overflow: "hidden" }}>
      <StatusBar isDark={isDark} />
      <div style={{ flex: 1, overflowY: "auto", display: "flex", flexDirection: "column" }}>
        {/* Hero */}
        <div style={{ padding: "32px 24px 24px", textAlign: "center" }}>
          <div style={{ width: 72, height: 72, borderRadius: 20, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", margin: "0 auto 16px", boxShadow: "0 8px 24px rgba(139,92,246,0.4)" }}>
            <span style={{ fontSize: 32 }}>🤝</span>
          </div>
          <div style={{ fontSize: 26, fontWeight: 800, color: text(isDark), letterSpacing: -0.5 }}>你的朋友邀请你</div>
          <div style={{ fontSize: 15, color: sub(isDark), marginTop: 6 }}>加入队友，一起找到最契合的伙伴</div>
        </div>

        {/* Shared card preview */}
        <div style={{ margin: "0 20px 24px", borderRadius: 16, background: card(isDark), border: `1px solid ${border(isDark)}`, padding: 16, boxShadow: isDark ? "0 4px 20px rgba(0,0,0,0.4)" : "0 4px 20px rgba(0,0,0,0.08)" }}>
          <div style={{ display: "flex", alignItems: "center", gap: 12, marginBottom: 12 }}>
            <Avatar name="Alex" size={48} isDark={isDark} />
            <div>
              <div style={{ fontSize: 16, fontWeight: 600, color: text(isDark) }}>Alex 邀请你</div>
              <div style={{ fontSize: 12, color: sub(isDark), marginTop: 2 }}>探索型协作者 · 游戏玩家</div>
            </div>
          </div>
          <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.6, marginBottom: 12 }}>
            「在竞争中寻找陪伴，在探索中发现意义...」
          </div>
          <div style={{ display: "flex", flexWrap: "wrap", gap: 6 }}>
            {["游戏玩家", "户外探险", "重视陪伴"].map(t => (
              <div key={t} style={{ borderRadius: 4, background: isDark ? "rgba(139,92,246,0.12)" : "rgba(139,92,246,0.06)", border: "1px solid rgba(139,92,246,0.2)", padding: "3px 8px" }}>
                <span style={{ fontSize: 11, color: "var(--primary)" }}>{t}</span>
              </div>
            ))}
          </div>
        </div>

        {/* Features */}
        <div style={{ padding: "0 20px 24px" }}>
          {[
            { icon: "🤖", title: "AI队友", desc: "专属AI帮你构建灵魂画像" },
            { icon: "🔥", title: "AI破冰", desc: "不再尬聊，AI先帮你热身" },
            { icon: "💫", title: "精准匹配", desc: "128维人格向量，高度契合" },
          ].map(f => (
            <div key={f.title} style={{ display: "flex", gap: 12, marginBottom: 12, padding: "12px 14px", borderRadius: 10, background: isDark ? "#1E1E25" : "#FFFFFF" }}>
              <span style={{ fontSize: 24 }}>{f.icon}</span>
              <div>
                <div style={{ fontSize: 14, fontWeight: 600, color: text(isDark) }}>{f.title}</div>
                <div style={{ fontSize: 12, color: sub(isDark) }}>{f.desc}</div>
              </div>
            </div>
          ))}
        </div>

        {/* Invite code */}
        <div style={{ margin: "0 20px 24px", padding: "14px 16px", borderRadius: 12, background: isDark ? "rgba(139,92,246,0.08)" : "rgba(139,92,246,0.05)", border: "1px solid rgba(139,92,246,0.2)" }}>
          <div style={{ fontSize: 12, color: sub(isDark), marginBottom: 6 }}>邀请码（自动填充）</div>
          <div style={{ display: "flex", alignItems: "center", gap: 10 }}>
            <div style={{ flex: 1, borderRadius: 8, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "10px 14px" }}>
              <span style={{ fontSize: 18, fontWeight: 700, color: "var(--primary)", letterSpacing: 2 }}>ALEX8888</span>
            </div>
            <div style={{ borderRadius: 8, background: isDark ? "#2A2A33" : "#E9ECEF", padding: "10px 14px", cursor: "pointer" }}>
              <span style={{ fontSize: 13, color: sub(isDark) }}>复制</span>
            </div>
          </div>
        </div>

        {/* CTA */}
        <div style={{ padding: "0 20px 40px", display: "flex", flexDirection: "column", gap: 12 }}>
          <div style={{ height: 56, borderRadius: 12, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer", boxShadow: "0 6px 20px rgba(139,92,246,0.4)" }}>
            <Download size={20} color="#FFFFFF" />
            <span style={{ fontSize: 16, fontWeight: 700, color: "#FFFFFF", marginLeft: 10 }}>下载队友APP</span>
          </div>
          <div style={{ display: "flex", gap: 12 }}>
            <div style={{ flex: 1, height: 44, borderRadius: 10, background: isDark ? "#1E1E25" : "#F1F3F5", border: `1px solid ${border(isDark)}`, display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
              <span style={{ fontSize: 13, color: sub(isDark) }}>🍎 App Store</span>
            </div>
            <div style={{ flex: 1, height: 44, borderRadius: 10, background: isDark ? "#1E1E25" : "#F1F3F5", border: `1px solid ${border(isDark)}`, display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
              <span style={{ fontSize: 13, color: sub(isDark) }}>🤖 Google Play</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
