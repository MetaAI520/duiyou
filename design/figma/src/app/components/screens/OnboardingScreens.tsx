import { StatusBar } from "../StatusBar";
import { Avatar } from "../Avatar";
import { ChatBubble } from "../ChatBubble";
import { Sparkles, Phone, MessageSquare, ChevronRight, RefreshCw, Check } from "lucide-react";

interface ScreenProps {
  isDark: boolean;
}

const bg = (d: boolean) => (d ? "#0A0A0C" : "#F8F9FA");
const card = (d: boolean) => (d ? "#15151A" : "#FFFFFF");
const text = (d: boolean) => (d ? "#FFFFFF" : "#212529");
const sub = (d: boolean) => (d ? "#7C7C88" : "#868E96");
const border = (d: boolean) => (d ? "#2A2A33" : "#E9ECEF");

function PrimaryBtn({ label, gradient }: { label: string; gradient?: boolean }) {
  return (
    <div
      style={{
        height: 52,
        borderRadius: 12,
        background: gradient ? "var(--brand-gradient)" : "var(--primary)",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        cursor: "pointer",
      }}
    >
      <span style={{ fontSize: 16, fontWeight: 600, color: "#FFFFFF" }}>{label}</span>
    </div>
  );
}

function SecondaryBtn({ label, isDark }: { label: string; isDark: boolean }) {
  return (
    <div
      style={{
        height: 52,
        borderRadius: 12,
        background: "transparent",
        border: `1.5px solid ${isDark ? "#3A3A45" : "#DEE2E6"}`,
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        cursor: "pointer",
      }}
    >
      <span style={{ fontSize: 16, fontWeight: 500, color: isDark ? "#D8D8E0" : "#495057" }}>{label}</span>
    </div>
  );
}

export function SplashScreen({ isDark }: ScreenProps) {
  const bgColor = isDark ? "#0A0A0C" : "var(--brand-50)";
  return (
    <div style={{ height: "100%", background: bgColor, display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", position: "relative", overflow: "hidden" }}>
      <StatusBar isDark={isDark} />
      {/* Background glow */}
      <div style={{ position: "absolute", top: "20%", left: "50%", transform: "translateX(-50%)", width: 300, height: 300, borderRadius: "50%", background: "radial-gradient(circle, rgba(139,92,246,0.25) 0%, rgba(124,58,237,0.1) 50%, transparent 70%)", pointerEvents: "none" }} />

      <div style={{ flex: 1, display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", gap: 24, padding: "0 32px" }}>
        {/* Logo */}
        <div
          style={{
            width: 100,
            height: 100,
            borderRadius: 28,
            background: "var(--brand-gradient)",
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            boxShadow: "0 20px 60px rgba(139,92,246,0.4)",
          }}
        >
          <span style={{ fontSize: 48 }}>🤝</span>
        </div>

        {/* Title */}
        <div style={{ textAlign: "center" }}>
          <div style={{ fontSize: 40, fontWeight: 800, color: text(isDark), letterSpacing: -1.5, lineHeight: 1 }}>队友</div>
          <div style={{ fontSize: 14, color: sub(isDark), marginTop: 8, letterSpacing: 2 }}>duiyou</div>
        </div>

        <div
          style={{
            borderRadius: 9999,
            background: isDark ? "rgba(139,92,246,0.15)" : "rgba(139,92,246,0.1)",
            border: "1px solid rgba(139,92,246,0.3)",
            padding: "6px 16px",
          }}
        >
          <span style={{ fontSize: 13, color: "var(--primary)", fontWeight: 500 }}>✨ AI原生社交</span>
        </div>
      </div>

      {/* Loading indicator */}
      <div style={{ paddingBottom: 60, display: "flex", flexDirection: "column", alignItems: "center", gap: 16 }}>
        <div style={{ width: 200, height: 2, borderRadius: 1, background: isDark ? "#1E1E25" : "#E9ECEF", overflow: "hidden" }}>
          <div style={{ width: "70%", height: "100%", borderRadius: 1, background: "var(--brand-gradient)" }} />
        </div>
        <div style={{ fontSize: 12, color: sub(isDark) }}>AI正在准备...</div>
      </div>
    </div>
  );
}

export function LoginScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ flex: 1, padding: "32px 24px 32px", display: "flex", flexDirection: "column", gap: 32 }}>
        {/* Header */}
        <div>
          <div style={{ fontSize: 28, fontWeight: 800, color: text(isDark), letterSpacing: -0.8 }}>欢迎回来 👋</div>
          <div style={{ fontSize: 15, color: sub(isDark), marginTop: 8 }}>用手机号登录或注册账号</div>
        </div>

        {/* Phone input */}
        <div style={{ display: "flex", flexDirection: "column", gap: 16 }}>
          <div style={{ display: "flex", gap: 12 }}>
            <div style={{ width: 72, height: 52, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", border: `1px solid ${border(isDark)}`, display: "flex", alignItems: "center", justifyContent: "center" }}>
              <span style={{ fontSize: 14, color: text(isDark), fontWeight: 500 }}>+86</span>
            </div>
            <div style={{ flex: 1, height: 52, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", border: `2px solid var(--primary)`, display: "flex", alignItems: "center", paddingLeft: 16 }}>
              <Phone size={16} color="#7C7C88" />
              <span style={{ fontSize: 15, color: isDark ? "#D8D8E0" : "#495057", marginLeft: 10 }}>138 0000 0000</span>
            </div>
          </div>

          {/* Verification code */}
          <div style={{ display: "flex", gap: 12 }}>
            <div style={{ flex: 1, height: 52, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", border: `1px solid ${border(isDark)}`, display: "flex", alignItems: "center", paddingLeft: 16 }}>
              <span style={{ fontSize: 15, color: sub(isDark) }}>请输入验证码</span>
            </div>
            <div style={{ height: 52, borderRadius: 12, background: "rgba(139,92,246,0.12)", border: "1px solid rgba(139,92,246,0.3)", padding: "0 16px", display: "flex", alignItems: "center", justifyContent: "center" }}>
              <span style={{ fontSize: 14, color: "var(--primary)", fontWeight: 600, whiteSpace: "nowrap" }}>发送验证码</span>
            </div>
          </div>
        </div>

        <PrimaryBtn label="登录 / 注册" />

        {/* Divider */}
        <div style={{ display: "flex", alignItems: "center", gap: 16 }}>
          <div style={{ flex: 1, height: 1, background: border(isDark) }} />
          <span style={{ fontSize: 13, color: sub(isDark) }}>或</span>
          <div style={{ flex: 1, height: 1, background: border(isDark) }} />
        </div>

        {/* WeChat */}
        <div style={{ height: 52, borderRadius: 12, background: "#07C160", display: "flex", alignItems: "center", justifyContent: "center", gap: 10, cursor: "pointer" }}>
          <span style={{ fontSize: 20 }}>💬</span>
          <span style={{ fontSize: 16, fontWeight: 600, color: "#FFFFFF" }}>微信登录</span>
        </div>
      </div>

      {/* Privacy */}
      <div style={{ padding: "16px 24px 40px", textAlign: "center" }}>
        <span style={{ fontSize: 12, color: sub(isDark) }}>登录即代表同意 </span>
        <span style={{ fontSize: 12, color: "var(--primary)" }}>《用户协议》</span>
        <span style={{ fontSize: 12, color: sub(isDark) }}> 和 </span>
        <span style={{ fontSize: 12, color: "var(--primary)" }}>《隐私政策》</span>
      </div>
    </div>
  );
}

export function AgeVerificationScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ flex: 1, padding: "32px 24px", display: "flex", flexDirection: "column", gap: 32 }}>
        <div style={{ textAlign: "center" }}>
          <div style={{ fontSize: 48, marginBottom: 16 }}>🔞</div>
          <div style={{ fontSize: 24, fontWeight: 700, color: text(isDark) }}>年龄验证</div>
          <div style={{ fontSize: 14, color: sub(isDark), marginTop: 8 }}>队友需要你年满 18 岁才能使用</div>
        </div>

        {/* Date picker mockup */}
        <div style={{ borderRadius: 16, background: card(isDark), border: `1px solid ${border(isDark)}`, overflow: "hidden" }}>
          <div style={{ padding: "16px 20px", borderBottom: `1px solid ${border(isDark)}` }}>
            <div style={{ fontSize: 13, color: sub(isDark) }}>出生日期</div>
          </div>
          <div style={{ display: "flex", padding: "8px 0" }}>
            {["年", "月", "日"].map((unit, i) => (
              <div key={unit} style={{ flex: 1, display: "flex", flexDirection: "column", alignItems: "center" }}>
                {[i === 0 ? "2001" : i === 1 ? "3" : "15",
                  i === 0 ? "2002" : i === 1 ? "4" : "16",
                  i === 0 ? "2003" : i === 1 ? "5" : "17"].map((val, vi) => (
                  <div key={val} style={{
                    padding: "10px 0", fontSize: vi === 1 ? 17 : 14, fontWeight: vi === 1 ? 600 : 400,
                    color: vi === 1 ? (isDark ? "#FFFFFF" : "#212529") : sub(isDark), opacity: vi === 1 ? 1 : 0.4,
                    width: "100%", textAlign: "center",
                  }}>
                    {val} {unit}
                  </div>
                ))}
              </div>
            ))}
          </div>
          <div style={{ height: 40, background: isDark ? "rgba(139,92,246,0.08)" : "rgba(139,92,246,0.06)", borderTop: `1px solid ${border(isDark)}`, display: "flex", alignItems: "center", justifyContent: "center" }}>
            <div style={{ height: 36, width: "90%", borderRadius: 8, background: isDark ? "rgba(255,255,255,0.04)" : "rgba(0,0,0,0.02)", border: `1px solid rgba(139,92,246,0.2)` }} />
          </div>
        </div>

        <div style={{ borderRadius: 12, background: isDark ? "rgba(30,162,89,0.12)" : "rgba(30,162,89,0.08)", border: "1px solid rgba(30,162,89,0.25)", padding: "12px 16px", display: "flex", gap: 10 }}>
          <span style={{ fontSize: 14 }}>✅</span>
          <span style={{ fontSize: 13, color: "#2BD171" }}>你的年龄信息不会被分享给其他用户</span>
        </div>

        <PrimaryBtn label="确认，我已满18岁" />
        <div style={{ textAlign: "center" }}>
          <span style={{ fontSize: 13, color: sub(isDark) }}>未满18岁？</span>
          <span style={{ fontSize: 13, color: "var(--primary)" }}> 切换青少年模式</span>
        </div>
      </div>
    </div>
  );
}

export function AICompanionIntroScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column", overflow: "hidden" }}>
      <StatusBar isDark={isDark} />
      <div style={{ flex: 1, display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", padding: "24px 24px 40px", gap: 32 }}>
        {/* AI Avatar illustration */}
        <div style={{ position: "relative" }}>
          <div style={{
            width: 140,
            height: 140,
            borderRadius: 9999,
            background: "var(--brand-gradient)",
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            boxShadow: "0 0 0 12px rgba(139,92,246,0.1), 0 0 0 24px rgba(139,92,246,0.05)",
          }}>
            <span style={{ fontSize: 64 }}>🤖</span>
          </div>
          <div style={{
            position: "absolute",
            bottom: 4,
            right: 4,
            width: 32,
            height: 32,
            borderRadius: 9999,
            background: "#2BD171",
            border: `3px solid ${bg(isDark)}`,
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
          }}>
            <span style={{ fontSize: 14 }}>✨</span>
          </div>
        </div>

        <div style={{ textAlign: "center", gap: 12, display: "flex", flexDirection: "column" }}>
          <div style={{ fontSize: 26, fontWeight: 800, color: text(isDark), letterSpacing: -0.6 }}>你好！</div>
          <div style={{ fontSize: 22, fontWeight: 700, color: text(isDark), letterSpacing: -0.4 }}>
            我是你的 <span style={{ background: "linear-gradient(135deg, var(--primary), var(--brand-700))", WebkitBackgroundClip: "text", WebkitTextFillColor: "transparent" }}>AI队友</span>
          </div>
          <div style={{ fontSize: 15, color: sub(isDark), lineHeight: 1.6, maxWidth: 280 }}>
            我会通过聊天了解你，帮你找到最契合的伙伴，在你们相遇前帮你"破冰"
          </div>
        </div>

        {/* Features */}
        {[
          { icon: "🧬", title: "智能画像", desc: "通过对话构建你的人格向量" },
          { icon: "🔥", title: "AI破冰", desc: "用你的风格和对方AI聊天" },
          { icon: "💡", title: "话术辅助", desc: "随时帮你想话题、润色消息" },
        ].map((f) => (
          <div key={f.title} style={{ display: "flex", alignItems: "center", gap: 14, padding: "12px 16px", borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", width: "100%" }}>
            <span style={{ fontSize: 24, width: 36 }}>{f.icon}</span>
            <div>
              <div style={{ fontSize: 14, fontWeight: 600, color: text(isDark) }}>{f.title}</div>
              <div style={{ fontSize: 12, color: sub(isDark) }}>{f.desc}</div>
            </div>
          </div>
        ))}
      </div>

      <div style={{ padding: "0 24px 50px", display: "flex", flexDirection: "column", gap: 12 }}>
        <PrimaryBtn label="开始聊聊 ✨" gradient />
        <SecondaryBtn label="跳过" isDark={isDark} />
      </div>
    </div>
  );
}

export function AIConversationFlowScreen({ isDark }: ScreenProps) {
  const messages = [
    { type: "ai-companion" as const, text: "你好！我是你的AI队友 🤝 先来聊聊，你平时最喜欢做什么呢？", time: "09:00" },
    { type: "self" as const, text: "我喜欢打游戏，看电影，偶尔爬山", time: "09:01" },
    { type: "ai-companion" as const, text: "哇，游戏玩什么类型的？我感觉你是个喜欢有挑战感体验的人～", time: "09:01" },
    { type: "self" as const, text: "主要玩MOBA和策略游戏，喜欢和朋友一起玩", time: "09:02" },
    { type: "ai-companion" as const, text: "社交属性很强！而且你提到了朋友，看来「陪伴感」对你来说很重要 🎯\n\n我在学习你的性格模式了，继续聊！", time: "09:02" },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      {/* TopNav */}
      <div style={{ height: 44, display: "flex", alignItems: "center", justifyContent: "center", borderBottom: `1px solid ${border(isDark)}`, padding: "0 16px", position: "relative" }}>
        <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
          <div style={{ width: 32, height: 32, borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", boxShadow: "0 0 0 2px rgba(139,92,246,0.3)" }}>
            <span style={{ fontSize: 16 }}>🤖</span>
          </div>
          <div>
            <div style={{ fontSize: 15, fontWeight: 600, color: text(isDark) }}>AI队友</div>
            <div style={{ fontSize: 11, color: "#2BD171" }}>● 正在分析你的性格</div>
          </div>
        </div>
        {/* Progress */}
        <div style={{ position: "absolute", right: 16, top: "50%", transform: "translateY(-50%)" }}>
          <div style={{ fontSize: 11, color: "var(--primary)", fontWeight: 600 }}>R5/10</div>
        </div>
      </div>

      {/* Progress bar */}
      <div style={{ height: 3, background: isDark ? "#1E1E25" : "#E9ECEF" }}>
        <div style={{ width: "50%", height: "100%", background: "var(--brand-gradient)" }} />
      </div>

      {/* Messages */}
      <div style={{ flex: 1, overflowY: "auto", padding: "16px" }}>
        <ChatBubble type="system" isDark={isDark}>开始对话 · 画像正在构建中</ChatBubble>
        {messages.map((m, i) => (
          <ChatBubble key={i} type={m.type} isDark={isDark} time={m.time}>
            {m.text}
          </ChatBubble>
        ))}
        {/* Typing indicator */}
        <div style={{ display: "flex", alignItems: "flex-start", gap: 8, marginTop: 8 }}>
          <div style={{ width: 32, height: 32, borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center" }}>
            <span style={{ fontSize: 14 }}>🤖</span>
          </div>
          <div style={{ borderRadius: "4px 18px 18px 18px", padding: "12px 14px", background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", gap: 4 }}>
            {[0,1,2].map(i => (
              <div key={i} style={{ width: 6, height: 6, borderRadius: 9999, background: "rgba(255,255,255,0.8)", animation: "bounce 1s infinite", animationDelay: `${i*0.15}s` }} />
            ))}
          </div>
        </div>
      </div>

      {/* Input */}
      <div style={{ padding: "12px 16px 20px", borderTop: `1px solid ${border(isDark)}`, display: "flex", gap: 10, alignItems: "flex-end" }}>
        <div style={{ flex: 1, minHeight: 44, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", padding: "0 14px" }}>
          <span style={{ fontSize: 14, color: sub(isDark) }}>说说你自己吧...</span>
        </div>
        <div style={{ width: 44, height: 44, borderRadius: 9999, background: "var(--primary)", display: "flex", alignItems: "center", justifyContent: "center" }}>
          <ChevronRight size={20} color="#FFFFFF" />
        </div>
      </div>
    </div>
  );
}

export function PersonaRevealScreen({ isDark }: ScreenProps) {
  const dimensions = [
    { label: "开放性", value: 82 },
    { label: "外向性", value: 71 },
    { label: "协作性", value: 88 },
    { label: "严谨性", value: 65 },
    { label: "情绪稳定", value: 74 },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ flex: 1, overflowY: "auto", padding: "0 0 24px" }}>
        {/* Header */}
        <div style={{ textAlign: "center", padding: "24px 24px 16px" }}>
          <div style={{ fontSize: 32, marginBottom: 8 }}>🎉</div>
          <div style={{ fontSize: 24, fontWeight: 800, color: text(isDark) }}>你的灵魂画像出炉了！</div>
          <div style={{ fontSize: 14, color: sub(isDark), marginTop: 6 }}>基于 10 轮深度对话，AI构建了你的人格向量</div>
        </div>

        {/* Persona card */}
        <div style={{ margin: "0 16px", borderRadius: 20, background: card(isDark), border: `1px solid ${border(isDark)}`, overflow: "hidden", boxShadow: isDark ? "0 4px 24px rgba(0,0,0,0.4)" : "0 4px 24px rgba(0,0,0,0.06)" }}>
          <div style={{ height: 4, background: "var(--brand-gradient)" }} />
          <div style={{ padding: 20 }}>
            <div style={{ display: "flex", alignItems: "center", gap: 14, marginBottom: 20 }}>
              <div style={{ width: 64, height: 64, borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", boxShadow: "0 0 0 3px rgba(139,92,246,0.3)" }}>
                <span style={{ fontSize: 28 }}>🦊</span>
              </div>
              <div>
                <div style={{ fontSize: 18, fontWeight: 700, color: text(isDark) }}>探索型协作者</div>
                <div style={{ fontSize: 13, color: sub(isDark) }}>你的AI人格原型</div>
              </div>
            </div>

            <div style={{ fontSize: 14, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.7, marginBottom: 20 }}>
              你是一个充满好奇心、重视陪伴感的人。喜欢在竞争中协作，追求有深度的连接。你的思维灵活，在游戏和创意中都能找到快乐，并善于带动周围人的氛围。
            </div>

            {/* Radar chart placeholder */}
            <div style={{ marginBottom: 16 }}>
              {dimensions.map((d) => (
                <div key={d.label} style={{ display: "flex", alignItems: "center", gap: 10, marginBottom: 10 }}>
                  <div style={{ width: 60, fontSize: 12, color: sub(isDark), textAlign: "right" }}>{d.label}</div>
                  <div style={{ flex: 1, height: 6, borderRadius: 3, background: isDark ? "#2A2A33" : "#E9ECEF", overflow: "hidden" }}>
                    <div style={{ width: `${d.value}%`, height: "100%", borderRadius: 3, background: "var(--brand-gradient)" }} />
                  </div>
                  <div style={{ width: 28, fontSize: 12, fontWeight: 600, color: "var(--primary)" }}>{d.value}</div>
                </div>
              ))}
            </div>

            {/* Tags */}
            <div style={{ display: "flex", flexWrap: "wrap", gap: 8 }}>
              {["游戏玩家", "策略思维", "重视陪伴", "喜欢挑战", "社交活跃"].map(tag => (
                <div key={tag} style={{ borderRadius: 4, background: isDark ? "rgba(139,92,246,0.15)" : "rgba(139,92,246,0.08)", border: "1px solid rgba(139,92,246,0.25)", padding: "3px 10px" }}>
                  <span style={{ fontSize: 12, color: "var(--primary)" }}>{tag}</span>
                </div>
              ))}
            </div>
          </div>
        </div>

        <div style={{ padding: "20px 16px 0", display: "flex", flexDirection: "column", gap: 12 }}>
          <PrimaryBtn label="确认画像" gradient />
          <div style={{ display: "flex", gap: 12 }}>
            <div style={{ flex: 1, height: 44, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", border: `1px solid ${border(isDark)}`, display: "flex", alignItems: "center", justifyContent: "center", gap: 6, cursor: "pointer" }}>
              <RefreshCw size={14} color={isDark ? "#D8D8E0" : "#495057"} />
              <span style={{ fontSize: 14, color: isDark ? "#D8D8E0" : "#495057" }}>重新生成</span>
            </div>
            <div style={{ flex: 1, height: 44, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", border: `1px solid ${border(isDark)}`, display: "flex", alignItems: "center", justifyContent: "center", gap: 6, cursor: "pointer" }}>
              <span style={{ fontSize: 14, color: isDark ? "#D8D8E0" : "#495057" }}>手动调整</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

export function PersonaEditScreen({ isDark }: ScreenProps) {
  const tags = [
    { label: "游戏玩家", active: true, confidence: 0.92 },
    { label: "MOBA爱好者", active: true, confidence: 0.88 },
    { label: "策略思维", active: true, confidence: 0.85 },
    { label: "重视陪伴", active: true, confidence: 0.90 },
    { label: "喜欢挑战", active: true, confidence: 0.78 },
    { label: "电影迷", active: false, confidence: 0.65 },
    { label: "户外运动", active: false, confidence: 0.60 },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", paddingLeft: 16, paddingRight: 16, borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>编辑画像</span>
        <div style={{ borderRadius: 8, background: "var(--primary)", padding: "6px 14px" }}>
          <span style={{ fontSize: 14, fontWeight: 600, color: "#FFFFFF" }}>保存</span>
        </div>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "16px" }}>
        {/* Dimensions */}
        {[
          { label: "兴趣爱好", tags: ["游戏玩家", "MOBA爱好者", "电影迷", "户外运动"] },
          { label: "性格特征", tags: ["策略思维", "重视陪伴", "喜欢挑战", "社交活跃"] },
          { label: "生活方式", tags: ["夜型人", "周末冒险家", "居家舒适"] },
        ].map((section) => (
          <div key={section.label} style={{ marginBottom: 24 }}>
            <div style={{ fontSize: 14, fontWeight: 600, color: text(isDark), marginBottom: 12 }}>{section.label}</div>
            <div style={{ display: "flex", flexWrap: "wrap", gap: 8 }}>
              {section.tags.map((tag) => {
                const t = tags.find(t => t.label === tag);
                const isActive = t?.active ?? false;
                return (
                  <div
                    key={tag}
                    style={{
                      borderRadius: 4,
                      background: isActive ? (isDark ? "rgba(139,92,246,0.15)" : "rgba(139,92,246,0.08)") : "transparent",
                      border: `1.5px solid ${isActive ? "var(--primary)" : (isDark ? "#3A3A45" : "#DEE2E6")}`,
                      padding: "6px 12px",
                      cursor: "pointer",
                      display: "flex",
                      alignItems: "center",
                      gap: 6,
                    }}
                  >
                    <span style={{ fontSize: 13, color: isActive ? "var(--primary)" : sub(isDark) }}>{tag}</span>
                    {t?.confidence && (
                      <span style={{ fontSize: 10, color: isActive ? "rgba(139,92,246,0.7)" : sub(isDark) }}>{Math.round((t.confidence || 0) * 100)}%</span>
                    )}
                  </div>
                );
              })}
              {/* Add tag */}
              <div style={{ borderRadius: 4, border: `1.5px dashed ${isDark ? "#3A3A45" : "#DEE2E6"}`, padding: "6px 12px", cursor: "pointer" }}>
                <span style={{ fontSize: 13, color: sub(isDark) }}>+ 添加</span>
              </div>
            </div>
          </div>
        ))}

        {/* AI suggestions */}
        <div style={{ borderRadius: 12, background: isDark ? "rgba(139,92,246,0.08)" : "rgba(139,92,246,0.04)", border: "1px solid rgba(139,92,246,0.2)", padding: 16 }}>
          <div style={{ fontSize: 12, color: "var(--primary)", fontWeight: 600, marginBottom: 10 }}>✨ AI推荐标签（基于你的对话）</div>
          <div style={{ display: "flex", flexWrap: "wrap", gap: 8 }}>
            {["竞技控", "团队合作", "深夜聊天者"].map(tag => (
              <div key={tag} style={{ borderRadius: 4, border: "1.5px dashed rgba(139,92,246,0.5)", padding: "5px 10px", cursor: "pointer" }}>
                <span style={{ fontSize: 12, color: "rgba(139,92,246,0.8)" }}>+ {tag}</span>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}

export function MatchUnlockedScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", overflow: "hidden" }}>
      <StatusBar isDark={isDark} />
      <div style={{ flex: 1, display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", gap: 32, padding: "0 32px" }}>
        {/* Celebration */}
        <div style={{ position: "relative" }}>
          {[...Array(12)].map((_, i) => (
            <div
              key={i}
              style={{
                position: "absolute",
                width: 6,
                height: 6,
                borderRadius: 9999,
                background: ["var(--primary)", "var(--brand-700)", "#2BD171", "#4DABF7", "#FBB040"][i % 5],
                top: `${50 + 60 * Math.sin((i / 12) * Math.PI * 2)}%`,
                left: `${50 + 60 * Math.cos((i / 12) * Math.PI * 2)}%`,
                transform: "translate(-50%,-50%)",
                opacity: 0.8,
              }}
            />
          ))}
          <div style={{
            width: 120,
            height: 120,
            borderRadius: 9999,
            background: "var(--brand-gradient)",
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            boxShadow: "0 0 0 16px rgba(139,92,246,0.1), 0 0 0 32px rgba(139,92,246,0.05)",
          }}>
            <Check size={52} color="#FFFFFF" strokeWidth={2.5} />
          </div>
        </div>

        <div style={{ textAlign: "center" }}>
          <div style={{ fontSize: 28, fontWeight: 800, color: text(isDark), letterSpacing: -0.6 }}>🎉 画像已就绪！</div>
          <div style={{ fontSize: 15, color: sub(isDark), marginTop: 10, lineHeight: 1.6 }}>
            你的灵魂画像已构建完成，现在可以开始智能匹配啦！
          </div>
        </div>

        {/* Stats */}
        <div style={{ display: "flex", gap: 20, width: "100%" }}>
          {[{ num: "128", label: "人格维度" }, { num: "10", label: "对话轮次" }, { num: "92%", label: "置信度" }].map(s => (
            <div key={s.label} style={{ flex: 1, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "16px 8px", textAlign: "center" }}>
              <div style={{ fontSize: 22, fontWeight: 800, color: "var(--primary)" }}>{s.num}</div>
              <div style={{ fontSize: 11, color: sub(isDark), marginTop: 2 }}>{s.label}</div>
            </div>
          ))}
        </div>

        <div style={{ width: "100%", display: "flex", flexDirection: "column", gap: 12 }}>
          <PrimaryBtn label="🔍 去发现" gradient />
          <SecondaryBtn label="稍后再说" isDark={isDark} />
        </div>
      </div>
    </div>
  );
}
