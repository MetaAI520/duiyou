import { StatusBar } from "../StatusBar";
import { Avatar } from "../Avatar";
import { ChatBubble } from "../ChatBubble";
import { Sparkles, Phone, Video, MoreHorizontal, Search, Edit, ChevronRight, Heart, Image, Smile, Mic } from "lucide-react";

interface ScreenProps { isDark: boolean; }

const bg = (d: boolean) => (d ? "#0A0A0C" : "#F8F9FA");
const card = (d: boolean) => (d ? "#15151A" : "#FFFFFF");
const text = (d: boolean) => (d ? "#FFFFFF" : "#212529");
const sub = (d: boolean) => (d ? "#7C7C88" : "#868E96");
const border = (d: boolean) => (d ? "#2A2A33" : "#E9ECEF");

export function ChatListEmptyScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 20, fontWeight: 700, color: text(isDark), flex: 1 }}>聊天</span>
        <Search size={22} color={isDark ? "#D8D8E0" : "#495057"} />
        <Edit size={22} color={isDark ? "#D8D8E0" : "#495057"} style={{ marginLeft: 16 }} />
      </div>
      <div style={{ flex: 1, display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", gap: 20 }}>
        <div style={{ width: 100, height: 100, borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", justifyContent: "center" }}>
          <span style={{ fontSize: 48 }}>💬</span>
        </div>
        <div style={{ textAlign: "center" }}>
          <div style={{ fontSize: 18, fontWeight: 700, color: text(isDark) }}>还没有对话</div>
          <div style={{ fontSize: 14, color: sub(isDark), marginTop: 6 }}>先和你的AI队友打个招呼吧</div>
        </div>
        <div style={{ height: 44, borderRadius: 12, background: "var(--brand-gradient)", padding: "0 24px", display: "flex", alignItems: "center", cursor: "pointer" }}>
          <span style={{ fontSize: 15, fontWeight: 600, color: "#FFFFFF" }}>开始聊天 ✨</span>
        </div>
      </div>
    </div>
  );
}

export function ChatListNormalScreen({ isDark }: ScreenProps) {
  const chats = [
    { id: "ai", name: "AI队友", last: "基于今天的对话，我为你更新了画像...", time: "刚刚", unread: 2, isAI: true, status: "online" as const },
    { id: "1", name: "晓雯", last: "哈哈哈那个视频太搞笑了", time: "09:30", unread: 1, isAI: false, status: "online" as const },
    { id: "2", name: "阿杰", last: "周末一起打游戏？", time: "昨天", unread: 0, isAI: false, status: "away" as const },
    { id: "3", name: "小美", last: "[AI替身] 你好，我是xxx的AI替身", time: "昨天", unread: 3, isAI: false, isIcebreak: true },
    { id: "4", name: "Lucas", last: "在上海的话可以约饭", time: "周一", unread: 0, isAI: false },
    { id: "5", name: "千千", last: "图片", time: "周日", unread: 0, isAI: false },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 20, fontWeight: 700, color: text(isDark), flex: 1 }}>聊天</span>
        <Search size={22} color={isDark ? "#D8D8E0" : "#495057"} />
        <Edit size={22} color={isDark ? "#D8D8E0" : "#495057"} style={{ marginLeft: 16 }} />
      </div>

      <div style={{ flex: 1, overflowY: "auto" }}>
        {chats.map((chat) => (
          <div
            key={chat.id}
            style={{
              display: "flex",
              alignItems: "center",
              gap: 14,
              padding: "12px 16px",
              borderBottom: `1px solid ${isDark ? "rgba(42,42,51,0.5)" : "rgba(233,236,239,0.5)"}`,
              background: chat.unread ? (isDark ? "rgba(139,92,246,0.04)" : "rgba(139,92,246,0.02)") : "transparent",
              cursor: "pointer",
            }}
          >
            <div style={{ position: "relative" }}>
              <Avatar name={chat.name} size={50} isAI={chat.isAI} isDark={isDark} status={(chat as any).status || "none"} />
              {(chat as any).isIcebreak && (
                <div style={{
                  position: "absolute", bottom: -2, right: -2,
                  borderRadius: 9999, background: "var(--primary)",
                  padding: "1px 4px", fontSize: 9, fontWeight: 700, color: "#FFFFFF",
                  border: `2px solid ${bg(isDark)}`,
                }}>🔥</div>
              )}
            </div>
            <div style={{ flex: 1, minWidth: 0 }}>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
                <div style={{ display: "flex", alignItems: "center", gap: 6 }}>
                  <span style={{ fontSize: 15, fontWeight: 600, color: text(isDark) }}>{chat.name}</span>
                  {chat.isAI && (
                    <div style={{ borderRadius: 4, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", padding: "1px 5px" }}>
                      <span style={{ fontSize: 10, fontWeight: 700, color: "#FFFFFF" }}>AI队友</span>
                    </div>
                  )}
                  {(chat as any).isIcebreak && (
                    <div style={{ borderRadius: 4, background: isDark ? "rgba(139,92,246,0.2)" : "rgba(139,92,246,0.1)", padding: "1px 5px" }}>
                      <span style={{ fontSize: 10, color: "var(--primary)" }}>🔥破冰中</span>
                    </div>
                  )}
                </div>
                <span style={{ fontSize: 12, color: sub(isDark) }}>{chat.time}</span>
              </div>
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginTop: 3 }}>
                <span style={{ fontSize: 13, color: sub(isDark), overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap", maxWidth: 220 }}>
                  {chat.last}
                </span>
                {chat.unread > 0 && (
                  <div style={{ width: 18, height: 18, borderRadius: 9999, background: "#E03131", display: "flex", alignItems: "center", justifyContent: "center" }}>
                    <span style={{ fontSize: 11, fontWeight: 700, color: "#FFFFFF" }}>{chat.unread}</span>
                  </div>
                )}
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function ChatListIcebreakScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 20, fontWeight: 700, color: text(isDark), flex: 1 }}>聊天</span>
        <Search size={22} color={isDark ? "#D8D8E0" : "#495057"} />
      </div>

      {/* Icebreak section header */}
      <div style={{ padding: "12px 16px 8px", display: "flex", alignItems: "center", gap: 8 }}>
        <div style={{ width: 4, height: 16, borderRadius: 2, background: "var(--primary)" }} />
        <span style={{ fontSize: 12, fontWeight: 600, color: sub(isDark), letterSpacing: 0.5 }}>破冰中 · AI替身正在工作</span>
      </div>

      <div style={{ padding: "0 16px 8px" }}>
        <div style={{
          display: "flex", alignItems: "center", gap: 14, padding: "12px 14px",
          borderRadius: 12, background: isDark ? "rgba(139,92,246,0.08)" : "rgba(139,92,246,0.05)",
          border: "1px solid rgba(139,92,246,0.2)", cursor: "pointer",
        }}>
          <div style={{ position: "relative" }}>
            <Avatar name="小美" size={50} isDark={isDark} />
            <div style={{
              position: "absolute", bottom: -2, right: -2,
              width: 20, height: 20, borderRadius: 9999,
              background: "linear-gradient(135deg, var(--primary), var(--brand-700))",
              border: `2px solid ${bg(isDark)}`,
              display: "flex", alignItems: "center", justifyContent: "center",
            }}>
              <span style={{ fontSize: 10 }}>🤖</span>
            </div>
          </div>
          <div style={{ flex: 1 }}>
            <div style={{ display: "flex", justifyContent: "space-between" }}>
              <span style={{ fontSize: 15, fontWeight: 600, color: text(isDark) }}>小美</span>
              <span style={{ fontSize: 12, color: "var(--primary)", fontWeight: 500 }}>第2/3轮</span>
            </div>
            <div style={{ fontSize: 13, color: sub(isDark), marginTop: 2 }}>AI替身: 你平时怎么放松的？</div>
            <div style={{ marginTop: 6, display: "flex", gap: 8 }}>
              <div style={{ height: 4, flex: 2, borderRadius: 2, background: "var(--primary)" }} />
              <div style={{ height: 4, flex: 1, borderRadius: 2, background: isDark ? "#2A2A33" : "#E9ECEF" }} />
            </div>
          </div>
        </div>
      </div>

      <div style={{ padding: "4px 16px 4px", display: "flex", alignItems: "center", gap: 8 }}>
        <div style={{ width: 4, height: 16, borderRadius: 2, background: isDark ? "#3A3A45" : "#DEE2E6" }} />
        <span style={{ fontSize: 12, fontWeight: 600, color: sub(isDark), letterSpacing: 0.5 }}>常规对话</span>
      </div>

      {[{ name: "晓雯", last: "哈哈哈那个视频太搞笑了", time: "09:30", unread: 1 },
        { name: "阿杰", last: "周末一起打游戏？", time: "昨天", unread: 0 }].map(c => (
        <div key={c.name} style={{ display: "flex", alignItems: "center", gap: 14, padding: "12px 16px", borderBottom: `1px solid ${isDark ? "rgba(42,42,51,0.5)" : "rgba(233,236,239,0.5)"}`, cursor: "pointer" }}>
          <Avatar name={c.name} size={50} isDark={isDark} />
          <div style={{ flex: 1 }}>
            <div style={{ display: "flex", justifyContent: "space-between" }}>
              <span style={{ fontSize: 15, fontWeight: 600, color: text(isDark) }}>{c.name}</span>
              <span style={{ fontSize: 12, color: sub(isDark) }}>{c.time}</span>
            </div>
            <span style={{ fontSize: 13, color: sub(isDark) }}>{c.last}</span>
          </div>
          {c.unread > 0 && (
            <div style={{ width: 18, height: 18, borderRadius: 9999, background: "#E03131", display: "flex", alignItems: "center", justifyContent: "center" }}>
              <span style={{ fontSize: 11, fontWeight: 700, color: "#FFFFFF" }}>{c.unread}</span>
            </div>
          )}
        </div>
      ))}
    </div>
  );
}

export function ChatDetailAIScreen({ isDark }: ScreenProps) {
  const messages = [
    { type: "system" as const, text: "今天 09:00" },
    { type: "ai-companion" as const, text: "早上好！🌅 我注意到你昨晚睡得不太好（根据你的发消息时间），今天感觉怎么样？", time: "09:02" },
    { type: "self" as const, text: "还行，就是有点困", time: "09:05" },
    { type: "ai-companion" as const, text: "需要我陪你聊聊还是先去补一觉？如果你想聊，我可以分享一个你可能感兴趣的话题~ 😄", time: "09:05" },
    { type: "self" as const, text: "聊吧，话题是什么", time: "09:07" },
    { type: "ai-companion" as const, text: "根据你的画像，你应该很喜欢策略游戏？最近有款新的战棋游戏很热，你有关注吗？\n\n顺便说，你的「情绪稳定度」今天分析是 74 分，比昨天高了 3 分 🎯", time: "09:07" },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 56, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}`, gap: 12, background: isDark ? "rgba(21,21,26,0.95)" : "rgba(255,255,255,0.95)", backdropFilter: "blur(20px)" }}>
        <div style={{ width: 40, height: 40, borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", boxShadow: "0 0 0 2px rgba(139,92,246,0.3), 0 0 0 4px rgba(124,58,237,0.15)" }}>
          <span style={{ fontSize: 20 }}>🤖</span>
        </div>
        <div style={{ flex: 1 }}>
          <div style={{ fontSize: 16, fontWeight: 600, color: text(isDark) }}>AI队友</div>
          <div style={{ fontSize: 12, color: "#2BD171" }}>● 画像更新中</div>
        </div>
        <Sparkles size={22} color="var(--primary)" />
        <MoreHorizontal size={22} color={isDark ? "#7C7C88" : "#868E96"} />
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "12px 16px" }}>
        {messages.map((m, i) => (
          <ChatBubble key={i} type={m.type} isDark={isDark} time={(m as any).time}>{m.text}</ChatBubble>
        ))}
      </div>

      <div style={{ padding: "10px 16px 24px", borderTop: `1px solid ${border(isDark)}`, background: isDark ? "rgba(21,21,26,0.95)" : "rgba(255,255,255,0.95)", backdropFilter: "blur(20px)" }}>
        <div style={{ display: "flex", gap: 8, alignItems: "flex-end" }}>
          <button style={{ width: 36, height: 36, borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", border: "none", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
            <Image size={18} color={isDark ? "#7C7C88" : "#868E96"} />
          </button>
          <div style={{ flex: 1, minHeight: 44, borderRadius: "12px 12px 4px 12px", background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", padding: "0 14px" }}>
            <span style={{ fontSize: 14, color: sub(isDark) }}>说点什么...</span>
          </div>
          <button style={{ width: 36, height: 36, borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", border: "none", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer", boxShadow: "0 2px 8px rgba(139,92,246,0.4)" }}>
            <Sparkles size={16} color="#FFFFFF" />
          </button>
          <button style={{ width: 44, height: 44, borderRadius: 9999, background: "var(--primary)", border: "none", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
            <Mic size={20} color="#FFFFFF" />
          </button>
        </div>
      </div>
    </div>
  );
}

export function ChatDetailIcebreakScreen({ isDark }: ScreenProps) {
  const messages = [
    { type: "system" as const, text: "AI替身破冰 · 第2/3轮" },
    { type: "ai-avatar" as const, text: "你好！我超喜欢你主页里的照片，看起来是爬山爱好者？我也喜欢户外～", time: "11:20", badge: true, hint: false },
    { type: "other" as const, text: "哈哈是的！这是上个月爬的太行山，很漂亮的", time: "11:22" },
    { type: "ai-avatar" as const, text: "太行山！我一直想去，那边的风景是不是特别壮观？你一般是自己去还是和朋友组队？", time: "11:23", badge: true, hint: true },
    { type: "other" as const, text: "基本都是和朋友，一个人不太安全", time: "11:25" },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      {/* TopNav */}
      <div style={{ height: 56, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}`, gap: 12, background: isDark ? "rgba(21,21,26,0.95)" : "rgba(255,255,255,0.95)", backdropFilter: "blur(20px)" }}>
        <Avatar name="小美" size={40} isDark={isDark} />
        <div style={{ flex: 1 }}>
          <div style={{ fontSize: 16, fontWeight: 600, color: text(isDark) }}>小美</div>
          <div style={{ fontSize: 12, color: sub(isDark) }}>契合度 87%</div>
        </div>
        <Phone size={22} color={isDark ? "#7C7C88" : "#868E96"} />
        <MoreHorizontal size={22} color={isDark ? "#7C7C88" : "#868E96"} />
      </div>

      {/* Icebreak status bar */}
      <div style={{ height: 36, background: isDark ? "rgba(139,92,246,0.1)" : "rgba(139,92,246,0.06)", borderBottom: `1px solid rgba(139,92,246,0.2)`, display: "flex", alignItems: "center", padding: "0 16px", gap: 8 }}>
        <span style={{ fontSize: 12 }}>🔥</span>
        <span style={{ fontSize: 12, color: "var(--primary)", fontWeight: 500 }}>AI替身破冰中（第2/3轮）</span>
        <div style={{ flex: 1 }} />
        <div style={{ display: "flex", gap: 4 }}>
          {[0,1,2].map(i => <div key={i} style={{ width: 20, height: 4, borderRadius: 2, background: i < 2 ? "var(--primary)" : (isDark ? "#2A2A33" : "#E9ECEF") }} />)}
        </div>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "12px 16px" }}>
        {messages.map((m, i) => (
          <ChatBubble key={i} type={m.type} isDark={isDark} time={(m as any).time} showAIBadge={(m as any).badge} showAIHint={(m as any).hint}>
            {m.text}
          </ChatBubble>
        ))}

        {/* Handshake result card */}
        <ChatBubble type="handshake" isDark={isDark}>
          <div style={{ fontSize: 13, fontWeight: 700, color: text(isDark), marginBottom: 10 }}>🤝 握手结果 · 共同话题TOP3</div>
          {[{ rank: 1, topic: "户外徒步", note: "都热爱自然" }, { rank: 2, topic: "策略游戏", note: "都是竞技型" }, { rank: 3, topic: "独立电影", note: "品味相近" }].map(t => (
            <div key={t.rank} style={{ display: "flex", alignItems: "center", gap: 10, marginBottom: 8 }}>
              <div style={{ width: 22, height: 22, borderRadius: 9999, background: t.rank === 1 ? "var(--primary)" : (isDark ? "#2A2A33" : "#E9ECEF"), display: "flex", alignItems: "center", justifyContent: "center" }}>
                <span style={{ fontSize: 11, fontWeight: 700, color: t.rank === 1 ? "#FFFFFF" : sub(isDark) }}>{t.rank}</span>
              </div>
              <div>
                <span style={{ fontSize: 13, fontWeight: 600, color: text(isDark) }}>{t.topic}</span>
                <span style={{ fontSize: 11, color: sub(isDark), marginLeft: 6 }}>{t.note}</span>
              </div>
            </div>
          ))}
        </ChatBubble>

        {/* Takeover banner */}
        <ChatBubble type="takeover" isDark={isDark}>接管</ChatBubble>
      </div>

      <div style={{ padding: "10px 16px 24px", borderTop: `1px solid ${border(isDark)}` }}>
        <div style={{ display: "flex", gap: 8, alignItems: "flex-end" }}>
          <div style={{ flex: 1, minHeight: 44, borderRadius: "12px 12px 4px 12px", background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", padding: "0 14px" }}>
            <span style={{ fontSize: 14, color: sub(isDark) }}>说点什么...</span>
          </div>
          <button style={{ width: 36, height: 36, borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", border: "none", display: "flex", alignItems: "center", justifyContent: "center" }}>
            <Sparkles size={16} color="#FFFFFF" />
          </button>
          <button style={{ width: 44, height: 44, borderRadius: 9999, background: "var(--primary)", border: "none", display: "flex", alignItems: "center", justifyContent: "center" }}>
            <ChevronRight size={20} color="#FFFFFF" />
          </button>
        </div>
      </div>
    </div>
  );
}

export function ChatDetailHumanScreen({ isDark }: ScreenProps) {
  const messages = [
    { type: "system" as const, text: "真人对话已开始" },
    { type: "other" as const, text: "好啊！周末我们一起去爬山吧～", time: "14:10" },
    { type: "self" as const, text: "可以！你有推荐的路线吗？我还没去过太行山那边", time: "14:12" },
    { type: "other" as const, text: "我知道一条超美的路线，适合新手，来回大概5小时，途中还有观景台", time: "14:13" },
    { type: "self" as const, text: "听起来很棒！需要提前准备什么吗", time: "14:15" },
    { type: "other" as const, text: "登山鞋+防晒+充足的水就够了，我那边有急救包可以共用😄", time: "14:16" },
  ];

  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 56, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}`, gap: 12, background: isDark ? "rgba(21,21,26,0.95)" : "rgba(255,255,255,0.95)" }}>
        <Avatar name="小美" size={40} isDark={isDark} status="online" />
        <div style={{ flex: 1 }}>
          <div style={{ fontSize: 16, fontWeight: 600, color: text(isDark) }}>小美</div>
          <div style={{ fontSize: 12, color: "#2BD171" }}>● 在线</div>
        </div>
        <Phone size={22} color={isDark ? "#7C7C88" : "#868E96"} />
        <Video size={22} color={isDark ? "#7C7C88" : "#868E96"} style={{ marginLeft: 12 }} />
        <MoreHorizontal size={22} color={isDark ? "#7C7C88" : "#868E96"} style={{ marginLeft: 12 }} />
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "12px 16px" }}>
        {messages.map((m, i) => (
          <ChatBubble key={i} type={m.type} isDark={isDark} time={(m as any).time}>{m.text}</ChatBubble>
        ))}
      </div>

      <div style={{ padding: "10px 16px 24px", borderTop: `1px solid ${border(isDark)}`, background: isDark ? "rgba(21,21,26,0.95)" : "rgba(255,255,255,0.95)" }}>
        <div style={{ display: "flex", gap: 8, alignItems: "flex-end" }}>
          <button style={{ width: 36, height: 36, borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", border: "none", display: "flex", alignItems: "center", justifyContent: "center" }}>
            <Smile size={18} color={isDark ? "#7C7C88" : "#868E96"} />
          </button>
          <div style={{ flex: 1, minHeight: 44, borderRadius: "12px 12px 4px 12px", background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", padding: "0 14px" }}>
            <span style={{ fontSize: 14, color: sub(isDark) }}>说点什么...</span>
          </div>
          <button style={{ width: 44, height: 44, borderRadius: 9999, background: "var(--primary)", border: "none", display: "flex", alignItems: "center", justifyContent: "center" }}>
            <ChevronRight size={20} color="#FFFFFF" />
          </button>
        </div>
      </div>
    </div>
  );
}

export function HandshakeResultCardScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column", padding: 16 }}>
      <StatusBar isDark={isDark} />
      <div style={{ marginTop: 12, marginBottom: 16 }}>
        <div style={{ fontSize: 20, fontWeight: 700, color: text(isDark) }}>🤝 握手结果</div>
        <div style={{ fontSize: 14, color: sub(isDark), marginTop: 4 }}>AI分析了你们的深度契合点</div>
      </div>

      <div style={{ borderRadius: 20, background: card(isDark), overflow: "hidden", flex: 1, boxShadow: isDark ? "0 4px 24px rgba(0,0,0,0.4)" : "0 4px 24px rgba(0,0,0,0.08)" }}>
        <div style={{ height: 2, background: "var(--brand-gradient)" }} />
        <div style={{ padding: 20 }}>
          {/* Avatars */}
          <div style={{ display: "flex", alignItems: "center", gap: 12, marginBottom: 20 }}>
            <Avatar name="我" size={48} isDark={isDark} isAI={false} />
            <div style={{ flex: 1, height: 2, background: "var(--brand-gradient)" }} />
            <div style={{ width: 36, height: 36, borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center" }}>
              <span style={{ fontSize: 16 }}>💫</span>
            </div>
            <div style={{ flex: 1, height: 2, background: "linear-gradient(90deg, var(--brand-700), var(--primary))" }} />
            <Avatar name="小美" size={48} isDark={isDark} />
          </div>

          {/* Match score */}
          <div style={{ textAlign: "center", marginBottom: 20 }}>
            <div style={{ fontSize: 48, fontWeight: 800, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", WebkitBackgroundClip: "text", WebkitTextFillColor: "transparent" }}>87%</div>
            <div style={{ fontSize: 14, color: sub(isDark) }}>契合度</div>
          </div>

          {/* Her portrait */}
          <div style={{ borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", padding: 14, marginBottom: 16 }}>
            <div style={{ fontSize: 12, color: "var(--primary)", fontWeight: 600, marginBottom: 8 }}>✨ 对方画像摘要</div>
            <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.6 }}>
              小美是一个充满活力的户外探险者，同时也有细腻的内心世界。她欣赏真诚的交流，喜欢有共同话题的深度连接。在团队中，她往往是组织者，同时也是最好的倾听者。
            </div>
          </div>

          {/* Common topics */}
          <div style={{ marginBottom: 20 }}>
            <div style={{ fontSize: 13, fontWeight: 600, color: text(isDark), marginBottom: 12 }}>共同话题 TOP3</div>
            {[{ rank: 1, topic: "户外徒步与自然探索", tag: "强共鸣" }, { rank: 2, topic: "策略游戏", tag: "中度" }, { rank: 3, topic: "独立电影", tag: "中度" }].map(t => (
              <div key={t.rank} style={{ display: "flex", alignItems: "center", gap: 12, marginBottom: 10, padding: "10px 12px", borderRadius: 10, background: isDark ? "#2A2A33" : "#F8F9FA" }}>
                <div style={{ width: 28, height: 28, borderRadius: 9999, background: t.rank === 1 ? "linear-gradient(135deg, var(--primary), var(--brand-700))" : (isDark ? "#3A3A45" : "#E9ECEF"), display: "flex", alignItems: "center", justifyContent: "center" }}>
                  <span style={{ fontSize: 12, fontWeight: 800, color: t.rank === 1 ? "#FFFFFF" : sub(isDark) }}>{t.rank}</span>
                </div>
                <span style={{ fontSize: 14, fontWeight: 500, color: text(isDark), flex: 1 }}>{t.topic}</span>
                <div style={{ borderRadius: 4, background: t.rank === 1 ? "rgba(139,92,246,0.15)" : (isDark ? "#2A2A33" : "#E9ECEF"), padding: "2px 8px" }}>
                  <span style={{ fontSize: 11, color: t.rank === 1 ? "var(--primary)" : sub(isDark) }}>{t.tag}</span>
                </div>
              </div>
            ))}
          </div>

          <div style={{ display: "flex", gap: 10 }}>
            <div style={{ flex: 1, height: 44, borderRadius: 12, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
              <span style={{ fontSize: 14, fontWeight: 600, color: "#FFFFFF" }}>选择话题开聊</span>
            </div>
            <div style={{ height: 44, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "0 14px", display: "flex", alignItems: "center" }}>
              <span style={{ fontSize: 14, color: sub(isDark) }}>跳过</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

export function AIAvatarBubbleScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", justifyContent: "center", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 16, fontWeight: 600, color: text(isDark) }}>AI替身消息气泡 · 示例</span>
      </div>

      <div style={{ flex: 1, padding: "24px 16px", display: "flex", flexDirection: "column", gap: 24 }}>
        <div>
          <div style={{ fontSize: 12, color: sub(isDark), marginBottom: 12 }}>AI队友消息（4/18/18/18）</div>
          <ChatBubble type="ai-companion" isDark={isDark} time="09:00">你好！我是你的AI队友，很高兴认识你～ 🤝</ChatBubble>
        </div>
        <div>
          <div style={{ fontSize: 12, color: sub(isDark), marginBottom: 12 }}>AI替身消息（60%透明渐变 + 🤖徽章）</div>
          <ChatBubble type="ai-avatar" isDark={isDark} time="09:01" showAIBadge showAIHint>你好！我超喜欢你主页里的照片，看起来是爬山爱好者？我也喜欢户外～</ChatBubble>
        </div>
        <div>
          <div style={{ fontSize: 12, color: sub(isDark), marginBottom: 12 }}>真人消息（自己）（18/4/18/18）</div>
          <ChatBubble type="self" isDark={isDark} time="09:02">好的！我在～</ChatBubble>
        </div>
        <div>
          <div style={{ fontSize: 12, color: sub(isDark), marginBottom: 12 }}>真人消息（对方）（全12px）</div>
          <ChatBubble type="other" isDark={isDark} time="09:03">哈哈好的，那周末见！</ChatBubble>
        </div>
        <div>
          <div style={{ fontSize: 12, color: sub(isDark), marginBottom: 12 }}>系统提示（全圆胶囊）</div>
          <ChatBubble type="system" isDark={isDark}>今天 09:00 · 对话开始</ChatBubble>
        </div>
      </div>
    </div>
  );
}

export function TakeoverBannerScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 56, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}`, gap: 12 }}>
        <Avatar name="小美" size={40} isDark={isDark} />
        <span style={{ fontSize: 16, fontWeight: 600, color: text(isDark), flex: 1 }}>小美</span>
        <MoreHorizontal size={22} color={isDark ? "#7C7C88" : "#868E96"} />
      </div>

      <div style={{ height: 36, background: isDark ? "rgba(139,92,246,0.12)" : "rgba(139,92,246,0.08)", display: "flex", alignItems: "center", paddingLeft: 16 }}>
        <span style={{ fontSize: 12, color: "var(--primary)" }}>🔥 AI替身破冰中（第3/3轮）· 最后一轮</span>
      </div>

      <div style={{ flex: 1, padding: "12px 16px", overflowY: "auto" }}>
        <ChatBubble type="ai-avatar" isDark={isDark} time="15:30" showAIBadge>感觉你是个很有趣的人！如果有机会的话，真的很想和你一起去探索新地方</ChatBubble>
        <ChatBubble type="other" isDark={isDark} time="15:32">哈哈谢谢！我也觉得你很有意思～</ChatBubble>
        <ChatBubble type="ai-avatar" isDark={isDark} time="15:33" showAIBadge showAIHint>这个周末有空吗？我知道一个超棒的地方</ChatBubble>
      </div>

      {/* Takeover banner - non-dismissible after round 3 */}
      <div style={{ padding: "0 16px 16px" }}>
        <div style={{ borderRadius: 16, background: "var(--brand-gradient)", padding: "16px 16px", display: "flex", alignItems: "center", justifyContent: "space-between", boxShadow: "0 4px 20px rgba(139,92,246,0.4)" }}>
          <div style={{ flex: 1 }}>
            <div style={{ display: "flex", alignItems: "center", gap: 8, marginBottom: 4 }}>
              <span style={{ fontSize: 18 }}>⚡</span>
              <span style={{ fontSize: 16, fontWeight: 700, color: "#FFFFFF" }}>该你上场了！</span>
            </div>
            <div style={{ fontSize: 12, color: "rgba(255,255,255,0.8)" }}>破冰已完成，真人接管对话</div>
          </div>
          <div style={{ borderRadius: 9999, background: "#FFFFFF", padding: "10px 18px", cursor: "pointer" }}>
            <span style={{ fontSize: 14, fontWeight: 700, color: "var(--primary)" }}>接管对话</span>
          </div>
        </div>
      </div>

      <div style={{ padding: "8px 16px 24px", borderTop: `1px solid ${border(isDark)}` }}>
        <div style={{ display: "flex", gap: 8 }}>
          <div style={{ flex: 1, height: 44, borderRadius: "12px 12px 4px 12px", background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", paddingLeft: 14 }}>
            <span style={{ fontSize: 14, color: sub(isDark) }}>接管后发消息...</span>
          </div>
          <div style={{ width: 44, height: 44, borderRadius: 9999, background: "#3A3A45", display: "flex", alignItems: "center", justifyContent: "center" }}>
            <ChevronRight size={20} color={isDark ? "#5C5C68" : "#ADB5BD"} />
          </div>
        </div>
      </div>
    </div>
  );
}

export function CircuitBreakerModalScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: "rgba(0,0,0,0.75)", display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "flex-end" }}>
      <StatusBar isDark={isDark} />
      {/* Blurred background hint */}
      <div style={{ flex: 1, width: "100%", display: "flex", alignItems: "center", justifyContent: "center" }}>
        <div style={{ width: 200, textAlign: "center", opacity: 0.3 }}>
          <Avatar name="小美" size={80} isDark={isDark} />
        </div>
      </div>

      {/* Modal */}
      <div style={{ width: "100%", borderRadius: "20px 20px 0 0", background: isDark ? "#15151A" : "#FFFFFF", overflow: "hidden" }}>
        <div style={{ height: 4, background: "#E03131" }} />
        <div style={{ padding: "24px 24px 48px" }}>
          <div style={{ textAlign: "center", marginBottom: 24 }}>
            <div style={{ fontSize: 48, marginBottom: 12 }}>⚠️</div>
            <div style={{ fontSize: 20, fontWeight: 700, color: text(isDark) }}>对方已识别AI身份</div>
            <div style={{ fontSize: 14, color: sub(isDark), marginTop: 8, lineHeight: 1.6 }}>
              对方正在使用AI破冰助手，真人即将接管对话。请选择你的应对方式：
            </div>
          </div>

          <div style={{ borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "14px 16px", marginBottom: 16 }}>
            <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.5 }}>
              💡 检测到对方的AI替身已发送了 3 条消息。对方的真人用户将在5秒内接管。双方AI已经建立了良好的对话基础。
            </div>
          </div>

          <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
            <div style={{ height: 52, borderRadius: 12, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
              <span style={{ fontSize: 16, fontWeight: 600, color: "#FFFFFF" }}>等待真人接管</span>
            </div>
            <div style={{ height: 52, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", border: `1.5px solid ${border(isDark)}`, display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
              <span style={{ fontSize: 16, fontWeight: 500, color: isDark ? "#D8D8E0" : "#495057" }}>跳过AI，直接真人聊</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

export function CrisisInterventionScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: "#C92A2A", display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", overflow: "hidden", position: "relative" }}>
      <StatusBar isDark={true} />
      {/* Breathing glow */}
      <div style={{
        position: "absolute", top: "50%", left: "50%", transform: "translate(-50%,-50%)",
        width: 400, height: 400, borderRadius: "50%",
        background: "radial-gradient(circle, rgba(255,255,255,0.15) 0%, rgba(255,255,255,0.05) 40%, transparent 70%)",
        animation: "pulse 1.6s ease-in-out infinite",
      }} />

      <div style={{ padding: "0 32px", textAlign: "center", position: "relative", zIndex: 1 }}>
        <div style={{ fontSize: 56, marginBottom: 20 }}>🫶</div>
        <div style={{ fontSize: 26, fontWeight: 800, color: "#FFFFFF", letterSpacing: -0.6, lineHeight: 1.3 }}>
          你现在还好吗？
        </div>
        <div style={{ fontSize: 15, color: "rgba(255,255,255,0.85)", marginTop: 12, lineHeight: 1.7 }}>
          我们注意到你的消息让我们有些担心。如果你现在需要帮助，请联系专业热线。
        </div>

        {/* Hotline */}
        <div style={{ borderRadius: 16, background: "rgba(255,255,255,0.15)", border: "1.5px solid rgba(255,255,255,0.3)", padding: "16px 20px", margin: "28px 0 24px" }}>
          <div style={{ fontSize: 13, color: "rgba(255,255,255,0.8)", marginBottom: 4 }}>24小时心理援助热线</div>
          <div style={{ fontSize: 32, fontWeight: 800, color: "#FFFFFF", letterSpacing: 1 }}>400-161-9995</div>
          <div style={{ fontSize: 12, color: "rgba(255,255,255,0.6)", marginTop: 4 }}>免费 · 保密 · 专业</div>
        </div>

        <div style={{ display: "flex", flexDirection: "column", gap: 12, width: "100%" }}>
          <div style={{ height: 52, borderRadius: 12, background: "#FFFFFF", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
            <span style={{ fontSize: 16, fontWeight: 700, color: "#C92A2A" }}>📞 立即联系热线</span>
          </div>
          <div style={{ height: 52, borderRadius: 12, background: "rgba(255,255,255,0.15)", border: "1.5px solid rgba(255,255,255,0.3)", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
            <span style={{ fontSize: 15, color: "#FFFFFF" }}>寻求专业帮助</span>
          </div>
          <div style={{ height: 44, display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
            <span style={{ fontSize: 14, color: "rgba(255,255,255,0.7)" }}>返回聊天</span>
          </div>
        </div>
      </div>
    </div>
  );
}

export function AIAssistantMenuScreen({ isDark }: ScreenProps) {
  const options = [
    { icon: "💡", title: "话题推荐", desc: "根据画像智能推荐聊天话题" },
    { icon: "🧠", title: "情绪感知", desc: "分析对方的情绪状态和偏好" },
    { icon: "✨", title: "话术润色", desc: "帮你把消息说得更自然" },
    { icon: "🎨", title: "AI共创", desc: "一起创作有趣的内容" },
  ];

  return (
    <div style={{ height: "100%", background: "rgba(0,0,0,0.5)", display: "flex", flexDirection: "column", justifyContent: "flex-end" }}>
      <StatusBar isDark={isDark} />
      <div style={{ flex: 1 }} />
      <div style={{ borderRadius: "20px 20px 0 0", background: isDark ? "#15151A" : "#FFFFFF", padding: "20px 20px 48px" }}>
        <div style={{ width: 36, height: 4, borderRadius: 2, background: isDark ? "#3A3A45" : "#DEE2E6", margin: "0 auto 20px" }} />
        <div style={{ fontSize: 16, fontWeight: 700, color: text(isDark), marginBottom: 16, paddingLeft: 4 }}>✨ AI辅助功能</div>
        {options.map((opt) => (
          <div key={opt.title} style={{ display: "flex", alignItems: "center", gap: 14, padding: "14px 16px", borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", marginBottom: 10, cursor: "pointer" }}>
            <span style={{ fontSize: 28, width: 40, textAlign: "center" }}>{opt.icon}</span>
            <div style={{ flex: 1 }}>
              <div style={{ fontSize: 15, fontWeight: 600, color: text(isDark) }}>{opt.title}</div>
              <div style={{ fontSize: 12, color: sub(isDark), marginTop: 2 }}>{opt.desc}</div>
            </div>
            <ChevronRight size={16} color={sub(isDark)} />
          </div>
        ))}
      </div>
    </div>
  );
}

export function MessageRecalledScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 56, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}`, gap: 12 }}>
        <Avatar name="小美" size={40} isDark={isDark} />
        <span style={{ fontSize: 16, fontWeight: 600, color: text(isDark), flex: 1 }}>小美</span>
      </div>

      <div style={{ flex: 1, padding: "12px 16px" }}>
        <ChatBubble type="system" isDark={isDark}>今天 14:00</ChatBubble>
        <ChatBubble type="other" isDark={isDark} time="14:01">你好呀！</ChatBubble>
        <ChatBubble type="self" isDark={isDark} time="14:02">你好～</ChatBubble>

        {/* Recalled message - self */}
        <div style={{ display: "flex", justifyContent: "flex-end", margin: "4px 0" }}>
          <span style={{ fontSize: 13, color: sub(isDark), fontStyle: "italic" }}>你撤回了一条消息</span>
        </div>

        <ChatBubble type="other" isDark={isDark} time="14:05">要不要一起爬山？</ChatBubble>

        {/* Recalled AI message */}
        <div style={{ display: "flex", justifyContent: "flex-start", margin: "4px 0", gap: 8 }}>
          <div style={{ width: 32, height: 32, borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center" }}>
            <span style={{ fontSize: 14 }}>🤖</span>
          </div>
          <span style={{ fontSize: 13, color: sub(isDark), fontStyle: "italic", alignSelf: "center" }}>AI队友已撤回一条消息</span>
        </div>
      </div>
    </div>
  );
}

export function ImageMessageScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 56, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}`, gap: 12 }}>
        <Avatar name="小美" size={40} isDark={isDark} status="online" />
        <span style={{ fontSize: 16, fontWeight: 600, color: text(isDark), flex: 1 }}>小美</span>
      </div>

      <div style={{ flex: 1, padding: "12px 16px", overflowY: "auto" }}>
        <ChatBubble type="other" isDark={isDark} time="10:00">看这个！太美了🏔️</ChatBubble>

        {/* Image message from other */}
        <div style={{ display: "flex", justifyContent: "flex-start", marginBottom: 4 }}>
          <div style={{
            borderRadius: 12, overflow: "hidden", maxWidth: "75%",
            background: isDark ? "#2A2A33" : "#E9ECEF",
            width: 200, height: 150,
            display: "flex", alignItems: "center", justifyContent: "center",
          }}>
            <div style={{ textAlign: "center" }}>
              <div style={{ fontSize: 32, marginBottom: 4 }}>🏔️</div>
              <div style={{ fontSize: 11, color: sub(isDark) }}>太行山风景照</div>
            </div>
          </div>
        </div>
        <div style={{ fontSize: 11, color: sub(isDark), marginBottom: 12 }}>10:01</div>

        <ChatBubble type="self" isDark={isDark} time="10:02">好漂亮！在哪里拍的？</ChatBubble>

        {/* Image uploading */}
        <div style={{ display: "flex", justifyContent: "flex-end", marginBottom: 4 }}>
          <div style={{ borderRadius: "18px 4px 18px 18px", overflow: "hidden", width: 180, height: 140, background: isDark ? "#1E1E25" : "#F1F3F5", position: "relative", display: "flex", alignItems: "center", justifyContent: "center" }}>
            <div style={{ textAlign: "center" }}>
              <div style={{ fontSize: 28, marginBottom: 4 }}>🖼️</div>
              <div style={{ fontSize: 11, color: sub(isDark) }}>上传中...</div>
            </div>
            {/* Progress bar */}
            <div style={{ position: "absolute", bottom: 0, left: 0, right: 0, height: 3, background: isDark ? "#2A2A33" : "#E9ECEF" }}>
              <div style={{ width: "65%", height: "100%", background: "var(--primary)", borderRadius: 1.5 }} />
            </div>
          </div>
        </div>
      </div>

      <div style={{ padding: "10px 16px 24px", borderTop: `1px solid ${border(isDark)}` }}>
        <div style={{ display: "flex", gap: 8 }}>
          <button style={{ width: 44, height: 44, borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", border: "none", display: "flex", alignItems: "center", justifyContent: "center" }}>
            <Image size={20} color={isDark ? "#7C7C88" : "#868E96"} />
          </button>
          <div style={{ flex: 1, height: 44, borderRadius: "12px 12px 4px 12px", background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", paddingLeft: 14 }}>
            <span style={{ fontSize: 14, color: sub(isDark) }}>说点什么...</span>
          </div>
          <button style={{ width: 44, height: 44, borderRadius: 9999, background: "var(--primary)", border: "none", display: "flex", alignItems: "center", justifyContent: "center" }}>
            <ChevronRight size={20} color="#FFFFFF" />
          </button>
        </div>
      </div>
    </div>
  );
}
