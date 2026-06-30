import { StatusBar } from "../StatusBar";
import { Avatar } from "../Avatar";
import { Heart, MessageCircle, Share, Image, X, Sparkles, Plus } from "lucide-react";

interface ScreenProps { isDark: boolean; }

const bg = (d: boolean) => (d ? "#0A0A0C" : "#F8F9FA");
const card = (d: boolean) => (d ? "#15151A" : "#FFFFFF");
const text = (d: boolean) => (d ? "#FFFFFF" : "#212529");
const sub = (d: boolean) => (d ? "#7C7C88" : "#868E96");
const border = (d: boolean) => (d ? "#2A2A33" : "#E9ECEF");

function FeedCard({ isDark, author, time, content, likes, comments, hasImage }: any) {
  return (
    <div style={{ borderRadius: 12, background: card(isDark), border: `1px solid ${border(isDark)}`, marginBottom: 12, overflow: "hidden" }}>
      <div style={{ padding: "14px 14px 10px" }}>
        <div style={{ display: "flex", alignItems: "center", gap: 10, marginBottom: 10 }}>
          <Avatar name={author} size={38} isDark={isDark} />
          <div style={{ flex: 1 }}>
            <div style={{ fontSize: 14, fontWeight: 600, color: text(isDark) }}>{author}</div>
            <div style={{ fontSize: 11, color: sub(isDark) }}>{time}</div>
          </div>
          <button style={{ background: "none", border: "none", cursor: "pointer" }}>
            <span style={{ fontSize: 18, color: sub(isDark) }}>···</span>
          </button>
        </div>
        <div style={{ fontSize: 14, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.6 }}>{content}</div>
      </div>
      {hasImage && (
        <div style={{ height: 160, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", justifyContent: "center" }}>
          <div style={{ textAlign: "center" }}>
            <span style={{ fontSize: 32, display: "block", marginBottom: 4 }}>🏔️</span>
            <span style={{ fontSize: 11, color: sub(isDark) }}>图片</span>
          </div>
        </div>
      )}
      <div style={{ padding: "10px 14px", display: "flex", gap: 20, borderTop: `1px solid ${border(isDark)}` }}>
        <button style={{ display: "flex", alignItems: "center", gap: 6, background: "none", border: "none", cursor: "pointer" }}>
          <Heart size={17} color={sub(isDark)} />
          <span style={{ fontSize: 13, color: sub(isDark) }}>{likes}</span>
        </button>
        <button style={{ display: "flex", alignItems: "center", gap: 6, background: "none", border: "none", cursor: "pointer" }}>
          <MessageCircle size={17} color={sub(isDark)} />
          <span style={{ fontSize: 13, color: sub(isDark) }}>{comments}</span>
        </button>
        <button style={{ display: "flex", alignItems: "center", gap: 6, background: "none", border: "none", cursor: "pointer", marginLeft: "auto" }}>
          <Share size={17} color={sub(isDark)} />
        </button>
      </div>
    </div>
  );
}

export function FeedAICuratedScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column", position: "relative" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 18, fontWeight: 700, color: text(isDark), flex: 1 }}>动态</span>
        <div style={{ display: "flex", borderRadius: 8, background: isDark ? "#1E1E25" : "#F1F3F5", overflow: "hidden" }}>
          {["推荐", "最新"].map((t, i) => (
            <div key={t} style={{ padding: "5px 14px", background: i === 0 ? "var(--primary)" : "transparent", cursor: "pointer" }}>
              <span style={{ fontSize: 13, color: i === 0 ? "#FFFFFF" : sub(isDark), fontWeight: i === 0 ? 600 : 400 }}>{t}</span>
            </div>
          ))}
        </div>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "12px 16px" }}>
        <div style={{ display: "flex", alignItems: "center", gap: 8, marginBottom: 12, padding: "8px 12px", borderRadius: 9999, background: isDark ? "rgba(139,92,246,0.08)" : "rgba(139,92,246,0.04)", border: "1px solid rgba(139,92,246,0.15)" }}>
          <Sparkles size={14} color="var(--primary)" />
          <span style={{ fontSize: 12, color: "var(--primary)" }}>基于你的兴趣标签，AI为你精选了 12 条动态</span>
        </div>

        <FeedCard isDark={isDark} author="小美" time="2小时前" content="今天爬了妙峰山，山顶的云雾真的太美了！推荐大家秋天去，红叶配云海简直绝了 🍁" likes={24} comments={8} hasImage />
        <FeedCard isDark={isDark} author="晓雯" time="昨天" content="安利一部新出的独立电影《暮光之谷》，意识流的拍摄手法但故事很打动人，喜欢文艺片的伙伴一定要看！" likes={15} comments={12} />
        <FeedCard isDark={isDark} author="阿杰" time="昨天" content="《战棋传说》新赛季开了，有人组队吗？我主坦克，需要几个好位和辅助 🎮" likes={31} comments={19} />
        <FeedCard isDark={isDark} author="Lucas" time="2天前" content="上海这几天天气超好，找个下午在外滩拍拍照，城市里也有很治愈的风景" likes={42} comments={5} hasImage />
      </div>

      {/* FAB */}
      <div style={{ position: "absolute", bottom: 90, right: 20 }}>
        <div style={{ width: 52, height: 52, borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", boxShadow: "0 4px 16px rgba(139,92,246,0.5)", cursor: "pointer" }}>
          <Plus size={24} color="#FFFFFF" />
        </div>
      </div>
    </div>
  );
}

export function FeedTimelineScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column", position: "relative" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 18, fontWeight: 700, color: text(isDark), flex: 1 }}>动态</span>
        <div style={{ display: "flex", borderRadius: 8, background: isDark ? "#1E1E25" : "#F1F3F5", overflow: "hidden" }}>
          {["推荐", "最新"].map((t, i) => (
            <div key={t} style={{ padding: "5px 14px", background: i === 1 ? "var(--primary)" : "transparent", cursor: "pointer" }}>
              <span style={{ fontSize: 13, color: i === 1 ? "#FFFFFF" : sub(isDark), fontWeight: i === 1 ? 600 : 400 }}>{t}</span>
            </div>
          ))}
        </div>
      </div>

      <div style={{ flex: 1, overflowY: "auto", padding: "12px 16px" }}>
        <div style={{ display: "flex", alignItems: "center", gap: 8, marginBottom: 12, padding: "6px 12px", borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5" }}>
          <div style={{ width: 8, height: 8, borderRadius: 9999, background: "#2BD171" }} />
          <span style={{ fontSize: 12, color: sub(isDark) }}>最新排序 · 实时更新</span>
        </div>
        <FeedCard isDark={isDark} author="千千" time="刚刚" content="今天终于通过了四级！撒花🎉" likes={3} comments={1} />
        <FeedCard isDark={isDark} author="晓雯" time="5分钟前" content="强推！最近发现了一家超好吃的火锅，在三里屯附近，人均80左右，汤底超鲜" likes={7} comments={4} hasImage />
        <FeedCard isDark={isDark} author="小美" time="2小时前" content="今天爬了妙峰山，山顶的云雾真的太美了！" likes={24} comments={8} hasImage />
      </div>

      <div style={{ position: "absolute", bottom: 90, right: 20 }}>
        <div style={{ width: 52, height: 52, borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", boxShadow: "0 4px 16px rgba(139,92,246,0.5)", cursor: "pointer" }}>
          <Plus size={24} color="#FFFFFF" />
        </div>
      </div>
    </div>
  );
}

export function FeedEmptyScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 18, fontWeight: 700, color: text(isDark) }}>动态</span>
      </div>
      <div style={{ flex: 1, display: "flex", flexDirection: "column", alignItems: "center", justifyContent: "center", gap: 20, padding: "0 32px" }}>
        <div style={{ width: 100, height: 100, borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", justifyContent: "center" }}>
          <span style={{ fontSize: 48 }}>📰</span>
        </div>
        <div style={{ textAlign: "center" }}>
          <div style={{ fontSize: 18, fontWeight: 700, color: text(isDark) }}>暂无动态</div>
          <div style={{ fontSize: 14, color: sub(isDark), marginTop: 6, lineHeight: 1.5 }}>先去发现一些新朋友，他们的动态会出现在这里</div>
        </div>
        <div style={{ height: 44, borderRadius: 12, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", padding: "0 24px", display: "flex", alignItems: "center", gap: 8, cursor: "pointer" }}>
          <span style={{ fontSize: 15, fontWeight: 600, color: "#FFFFFF" }}>去发现新朋友</span>
        </div>
      </div>
    </div>
  );
}

export function PostCreateScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: "rgba(0,0,0,0.5)", display: "flex", flexDirection: "column", justifyContent: "flex-end" }}>
      <StatusBar isDark={isDark} />
      <div style={{ flex: 1 }} />
      <div style={{ borderRadius: "20px 20px 0 0", background: isDark ? "#15151A" : "#FFFFFF", padding: "20px 16px 48px" }}>
        <div style={{ width: 36, height: 4, borderRadius: 2, background: isDark ? "#3A3A45" : "#DEE2E6", margin: "0 auto 20px" }} />
        <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: 16 }}>
          <div style={{ height: 36, borderRadius: 8, padding: "0 14px", display: "flex", alignItems: "center", background: "transparent", border: `1px solid ${border(isDark)}`, cursor: "pointer" }}>
            <span style={{ fontSize: 14, color: sub(isDark) }}>取消</span>
          </div>
          <span style={{ fontSize: 16, fontWeight: 700, color: text(isDark) }}>发布动态</span>
          <div style={{ height: 36, borderRadius: 8, padding: "0 14px", display: "flex", alignItems: "center", background: "var(--primary)", cursor: "pointer" }}>
            <span style={{ fontSize: 14, fontWeight: 600, color: "#FFFFFF" }}>发布</span>
          </div>
        </div>

        <div style={{ minHeight: 100, padding: "12px 0", borderBottom: `1px solid ${border(isDark)}`, marginBottom: 16 }}>
          <div style={{ fontSize: 15, color: sub(isDark) }}>分享你的想法...</div>
        </div>

        <div style={{ fontSize: 12, color: sub(isDark), textAlign: "right", marginBottom: 16 }}>0/500</div>

        {/* Image grid */}
        <div style={{ display: "grid", gridTemplateColumns: "repeat(3, 1fr)", gap: 8, marginBottom: 16 }}>
          <div style={{ aspectRatio: "1", borderRadius: 8, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", justifyContent: "center", border: `2px dashed ${border(isDark)}`, cursor: "pointer" }}>
            <div style={{ textAlign: "center" }}>
              <Image size={20} color={sub(isDark)} />
              <div style={{ fontSize: 10, color: sub(isDark), marginTop: 4 }}>添加图片</div>
            </div>
          </div>
          {[...Array(2)].map((_, i) => (
            <div key={i} style={{ aspectRatio: "1", borderRadius: 8, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", justifyContent: "center", border: `1px dashed ${border(isDark)}` }}>
              <div style={{ width: 20, height: 20, borderRadius: 9999, background: isDark ? "#2A2A33" : "#E9ECEF", display: "flex", alignItems: "center", justifyContent: "center" }}>
                <Plus size={12} color={sub(isDark)} />
              </div>
            </div>
          ))}
        </div>

        {/* AI co-create */}
        <div style={{ height: 44, borderRadius: 10, background: isDark ? "rgba(139,92,246,0.08)" : "rgba(139,92,246,0.05)", border: "1px solid rgba(139,92,246,0.2)", display: "flex", alignItems: "center", justifyContent: "center", gap: 8, cursor: "pointer" }}>
          <Sparkles size={16} color="var(--primary)" />
          <span style={{ fontSize: 13, color: "var(--primary)", fontWeight: 500 }}>✨ AI共创内容</span>
        </div>
      </div>
    </div>
  );
}

export function PostDetailScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: bg(isDark), display: "flex", flexDirection: "column" }}>
      <StatusBar isDark={isDark} />
      <div style={{ height: 44, display: "flex", alignItems: "center", padding: "0 16px", borderBottom: `1px solid ${border(isDark)}` }}>
        <span style={{ fontSize: 17, fontWeight: 600, color: text(isDark), flex: 1, textAlign: "center" }}>动态详情</span>
      </div>

      <div style={{ flex: 1, overflowY: "auto" }}>
        {/* Original post */}
        <div style={{ padding: 16, borderBottom: `1px solid ${border(isDark)}` }}>
          <div style={{ display: "flex", alignItems: "center", gap: 10, marginBottom: 12 }}>
            <Avatar name="小美" size={44} isDark={isDark} />
            <div>
              <div style={{ fontSize: 15, fontWeight: 600, color: text(isDark) }}>小美</div>
              <div style={{ fontSize: 12, color: sub(isDark) }}>2小时前</div>
            </div>
          </div>
          <div style={{ fontSize: 14, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.7, marginBottom: 12 }}>
            今天爬了妙峰山，山顶的云雾真的太美了！推荐大家秋天去，红叶配云海简直绝了 🍁 路上遇到了一只超可爱的小猫，整个人都被治愈了～
          </div>
          <div style={{ height: 200, borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", justifyContent: "center", marginBottom: 12 }}>
            <div style={{ textAlign: "center" }}><span style={{ fontSize: 40 }}>🏔️</span><div style={{ fontSize: 12, color: sub(isDark), marginTop: 4 }}>妙峰山风景</div></div>
          </div>
          <div style={{ display: "flex", gap: 20 }}>
            <div style={{ display: "flex", alignItems: "center", gap: 6 }}>
              <Heart size={18} color="var(--brand-700)" fill="var(--brand-700)" />
              <span style={{ fontSize: 14, color: text(isDark) }}>24</span>
            </div>
            <div style={{ display: "flex", alignItems: "center", gap: 6 }}>
              <MessageCircle size={18} color={sub(isDark)} />
              <span style={{ fontSize: 14, color: sub(isDark) }}>8</span>
            </div>
          </div>
        </div>

        {/* Comments */}
        {[
          { name: "晓雯", text: "好美啊！我也想去，什么时候出发记得叫上我", time: "1小时前" },
          { name: "阿杰", text: "妙峰山爬完脚不疼吗，之前去一次腿酸了3天😂", time: "45分钟前" },
          { name: "Lucas", text: "云雾照片可以分享一下吗，想设置壁纸", time: "20分钟前" },
        ].map(c => (
          <div key={c.name} style={{ display: "flex", gap: 10, padding: "12px 16px", borderBottom: `1px solid ${isDark ? "rgba(42,42,51,0.3)" : "rgba(233,236,239,0.3)"}` }}>
            <Avatar name={c.name} size={36} isDark={isDark} />
            <div style={{ flex: 1 }}>
              <div style={{ display: "flex", justifyContent: "space-between", marginBottom: 4 }}>
                <span style={{ fontSize: 13, fontWeight: 600, color: text(isDark) }}>{c.name}</span>
                <span style={{ fontSize: 11, color: sub(isDark) }}>{c.time}</span>
              </div>
              <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057" }}>{c.text}</div>
            </div>
          </div>
        ))}
      </div>

      {/* Comment input */}
      <div style={{ padding: "10px 16px 32px", borderTop: `1px solid ${border(isDark)}`, display: "flex", gap: 10 }}>
        <div style={{ flex: 1, height: 40, borderRadius: 20, background: isDark ? "#1E1E25" : "#F1F3F5", display: "flex", alignItems: "center", paddingLeft: 14 }}>
          <span style={{ fontSize: 14, color: sub(isDark) }}>写评论...</span>
        </div>
        <div style={{ width: 40, height: 40, borderRadius: 9999, background: "var(--primary)", display: "flex", alignItems: "center", justifyContent: "center" }}>
          <span style={{ color: "#FFFFFF", fontSize: 18 }}>↑</span>
        </div>
      </div>
    </div>
  );
}

export function AICoCreateScreen({ isDark }: ScreenProps) {
  return (
    <div style={{ height: "100%", background: "rgba(0,0,0,0.5)", display: "flex", flexDirection: "column", justifyContent: "flex-end" }}>
      <StatusBar isDark={isDark} />
      <div style={{ flex: 1 }} />
      <div style={{ borderRadius: "20px 20px 0 0", background: isDark ? "#15151A" : "#FFFFFF", padding: "20px 16px 48px" }}>
        <div style={{ width: 36, height: 4, borderRadius: 2, background: isDark ? "#3A3A45" : "#DEE2E6", margin: "0 auto 20px" }} />
        <div style={{ fontSize: 16, fontWeight: 700, color: text(isDark), marginBottom: 4 }}>✨ AI共创内容</div>
        <div style={{ fontSize: 13, color: sub(isDark), marginBottom: 20 }}>选择创作类型，AI根据你的画像帮你生成</div>

        <div style={{ display: "flex", gap: 10, marginBottom: 20 }}>
          {[{ emoji: "😂", label: "段子" }, { emoji: "🎭", label: "表情包" }, { emoji: "📖", label: "小故事" }].map(({ emoji, label }, i) => (
            <div
              key={label}
              style={{
                flex: 1, borderRadius: 12, padding: "14px 8px",
                background: i === 0 ? (isDark ? "rgba(139,92,246,0.15)" : "rgba(139,92,246,0.08)") : (isDark ? "#1E1E25" : "#F1F3F5"),
                border: `${i === 0 ? 2 : 1}px solid ${i === 0 ? "var(--primary)" : border(isDark)}`,
                display: "flex", flexDirection: "column", alignItems: "center", gap: 6, cursor: "pointer",
              }}
            >
              <span style={{ fontSize: 24 }}>{emoji}</span>
              <span style={{ fontSize: 12, color: i === 0 ? "var(--primary)" : sub(isDark) }}>{label}</span>
            </div>
          ))}
        </div>

        {/* Generated preview */}
        <div style={{ borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "14px 16px", marginBottom: 16 }}>
          <div style={{ display: "flex", alignItems: "center", gap: 6, marginBottom: 8 }}>
            <Sparkles size={14} color="var(--primary)" />
            <span style={{ fontSize: 12, color: "var(--primary)", fontWeight: 600 }}>AI生成预览</span>
          </div>
          <div style={{ fontSize: 14, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.6 }}>
            作为一个游戏玩家和爬山爱好者，你有没有想过把这两件事结合：在爬山的路上想象自己在打野外副本，路过的每块石头都是关卡BOSS 😂
          </div>
        </div>

        <div style={{ borderRadius: 12, background: isDark ? "#1E1E25" : "#F1F3F5", padding: 12, marginBottom: 16 }}>
          <div style={{ fontSize: 13, color: isDark ? "#D8D8E0" : "#495057", lineHeight: 1.5 }}>✏️ 在这里编辑你的版本...</div>
        </div>

        <div style={{ display: "flex", gap: 6, marginBottom: 16, alignItems: "center" }}>
          <div style={{ borderRadius: 9999, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", padding: "3px 10px" }}>
            <span style={{ fontSize: 10, fontWeight: 700, color: "#FFFFFF" }}>✨ AI生成</span>
          </div>
          <span style={{ fontSize: 11, color: sub(isDark) }}>将在发布时标注AI标识</span>
        </div>

        <div style={{ height: 44, borderRadius: 12, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center", cursor: "pointer" }}>
          <span style={{ fontSize: 14, fontWeight: 600, color: "#FFFFFF" }}>发布到动态</span>
        </div>
      </div>
    </div>
  );
}
