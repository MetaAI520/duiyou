import { useState } from "react";
import { ChevronRight, ChevronDown } from "lucide-react";

export interface ScreenEntry {
  id: string;
  label: string;
  labelEn?: string;
}

export interface ScreenCategory {
  id: string;
  label: string;
  icon: string;
  screens: ScreenEntry[];
}

export const SCREEN_CATEGORIES: ScreenCategory[] = [
  {
    id: "onboarding",
    label: "引导流程",
    icon: "🚀",
    screens: [
      { id: "splash", label: "Splash 启动页" },
      { id: "login", label: "Login 登录" },
      { id: "age-verification", label: "Age Verification 年龄验证" },
      { id: "ai-companion-intro", label: "AI Companion Intro" },
      { id: "ai-conversation-flow", label: "AI Conversation Flow" },
      { id: "persona-reveal", label: "Persona Reveal 画像揭晓" },
      { id: "persona-edit", label: "Persona Edit 编辑画像" },
      { id: "match-unlocked", label: "Match Unlocked 解锁匹配" },
    ],
  },
  {
    id: "chat",
    label: "聊天",
    icon: "💬",
    screens: [
      { id: "chat-list-empty", label: "Chat List Empty 空列表" },
      { id: "chat-list-normal", label: "Chat List Normal 正常列表" },
      { id: "chat-list-icebreak", label: "Chat List Icebreak 破冰中" },
      { id: "chat-detail-ai", label: "Chat Detail AI Mode" },
      { id: "chat-detail-icebreak", label: "Chat Detail Icebreak Mode" },
      { id: "chat-detail-human", label: "Chat Detail Human Mode" },
      { id: "handshake-result-card", label: "Handshake Result Card" },
      { id: "ai-avatar-bubble", label: "AI Avatar Message Bubble" },
      { id: "takeover-banner", label: "Takeover Banner 接管横幅" },
      { id: "circuit-breaker-modal", label: "Circuit Breaker Modal" },
      { id: "crisis-intervention", label: "Crisis Intervention 危机干预" },
      { id: "ai-assistant-menu", label: "AI Assistant Menu" },
      { id: "message-recalled", label: "Message Recalled 消息撤回" },
      { id: "image-message", label: "Image Message 图片消息" },
    ],
  },
  {
    id: "discovery",
    label: "发现/匹配",
    icon: "🧭",
    screens: [
      { id: "match-request", label: "Match Request 匹配请求" },
      { id: "match-card", label: "Match Card 匹配卡片" },
      { id: "match-result-explanation", label: "Match Result Explanation" },
      { id: "match-success", label: "Match Success 匹配成功" },
      { id: "handshake-waiting", label: "Handshake Waiting 握手等待" },
      { id: "topic-selection", label: "Topic Selection 话题选择" },
    ],
  },
  {
    id: "persona",
    label: "人格画像",
    icon: "🧬",
    screens: [
      { id: "persona-overview", label: "Persona Overview 画像总览" },
      { id: "personality-vector", label: "Personality Vector 向量" },
      { id: "persona-timeline", label: "Timeline 时间线" },
      { id: "memory-layers", label: "Memory Layers 记忆层" },
      { id: "edit-persona", label: "Edit Persona 编辑" },
      { id: "ai-operation-log", label: "AI Operation Log" },
    ],
  },
  {
    id: "settings",
    label: "设置",
    icon: "⚙️",
    screens: [
      { id: "settings-profile", label: "Profile 个人资料" },
      { id: "ai-settings", label: "AI Settings AI设置" },
      { id: "privacy", label: "Privacy 隐私" },
      { id: "notifications", label: "Notifications 通知" },
      { id: "appearance", label: "Appearance 外观" },
      { id: "settings-ai-log", label: "AI Operation Log 设置版" },
      { id: "about", label: "About 关于" },
    ],
  },
  {
    id: "feed",
    label: "动态流",
    icon: "📰",
    screens: [
      { id: "feed-ai-curated", label: "Feed AI Curated 推荐" },
      { id: "feed-timeline", label: "Feed Timeline 最新" },
      { id: "feed-empty", label: "Feed Empty 空状态" },
      { id: "post-create", label: "Post Create 发布" },
      { id: "post-detail", label: "Post Detail 详情" },
      { id: "ai-co-create", label: "AI Co-Create 共创" },
    ],
  },
  {
    id: "profile",
    label: "个人主页",
    icon: "👤",
    screens: [
      { id: "profile-own", label: "Profile Own 自己" },
      { id: "profile-others", label: "Profile Others 他人" },
      { id: "soul-portrait", label: "Soul Portrait 灵魂画像" },
      { id: "digital-identity-card", label: "Digital Identity Card" },
      { id: "profile-edit", label: "Profile Edit 编辑" },
    ],
  },
  {
    id: "memory",
    label: "记忆回廊",
    icon: "🏛️",
    screens: [
      { id: "memory-timeline", label: "Memory Timeline 时间线" },
      { id: "memory-highlight", label: "Memory Highlight 高亮详情" },
      { id: "memory-milestone", label: "Memory Milestone 里程碑" },
      { id: "memory-search", label: "Memory Search 搜索" },
    ],
  },
  {
    id: "relationship",
    label: "关系管家",
    icon: "💫",
    screens: [
      { id: "relationship-detail", label: "Relationship Detail 详情" },
      { id: "relationship-gradient", label: "Relationship Gradient 梯度" },
      { id: "relationship-reminder", label: "Relationship Reminder 提醒" },
      { id: "relationship-advice", label: "Relationship Advice 建议" },
    ],
  },
  {
    id: "notifications",
    label: "通知",
    icon: "🔔",
    screens: [
      { id: "notification-center", label: "Notification Center 通知中心" },
      { id: "notification-empty", label: "Notification Empty 空状态" },
      { id: "notification-settings", label: "Notification Settings 设置" },
    ],
  },
  {
    id: "growth",
    label: "增长",
    icon: "📈",
    screens: [
      { id: "share-card-portrait", label: "Share Card Portrait 分享" },
      { id: "share-card-highlight", label: "Share Card Highlight 高光" },
      { id: "invite-landing", label: "Invite Landing 邀请落地" },
    ],
  },
];

interface ScreenNavigatorProps {
  currentScreen: string;
  onSelectScreen: (id: string) => void;
}

export function ScreenNavigator({ currentScreen, onSelectScreen }: ScreenNavigatorProps) {
  const [collapsed, setCollapsed] = useState<Record<string, boolean>>({});

  const toggleCategory = (catId: string) => {
    setCollapsed((prev) => ({ ...prev, [catId]: !prev[catId] }));
  };

  return (
    <div
      style={{
        width: 260,
        height: "100%",
        overflowY: "auto",
        background: "#15151A",
        borderRight: "1px solid #2A2A33",
        flexShrink: 0,
      }}
    >
      {/* Header */}
      <div style={{ padding: "16px 16px 12px", borderBottom: "1px solid #2A2A33" }}>
        <div style={{ fontSize: 18, fontWeight: 700, color: "#FFFFFF", letterSpacing: -0.5 }}>队友</div>
        <div style={{ fontSize: 11, color: "#7C7C88", marginTop: 2 }}>duiyou · {SCREEN_CATEGORIES.reduce((s, c) => s + c.screens.length, 0)} screens</div>
      </div>

      {/* Categories */}
      {SCREEN_CATEGORIES.map((cat) => {
        const isOpen = !collapsed[cat.id];
        return (
          <div key={cat.id}>
            <button
              onClick={() => toggleCategory(cat.id)}
              style={{
                width: "100%",
                display: "flex",
                alignItems: "center",
                gap: 8,
                padding: "8px 16px",
                background: "none",
                border: "none",
                cursor: "pointer",
                color: "#D8D8E0",
              }}
            >
              <span style={{ fontSize: 13 }}>{cat.icon}</span>
              <span style={{ fontSize: 12, fontWeight: 600, flex: 1, textAlign: "left", color: "#A6A6B0", letterSpacing: 0.3 }}>
                {cat.label.toUpperCase()}
              </span>
              <span style={{ color: "#5C5C68" }}>
                {isOpen ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
              </span>
            </button>

            {isOpen && cat.screens.map((screen) => {
              const isActive = currentScreen === `${cat.id}/${screen.id}`;
              return (
                <button
                  key={screen.id}
                  onClick={() => onSelectScreen(`${cat.id}/${screen.id}`)}
                  style={{
                    width: "100%",
                    textAlign: "left",
                    padding: "6px 16px 6px 36px",
                    background: isActive ? "rgba(139,92,246,0.12)" : "none",
                    border: "none",
                    cursor: "pointer",
                    borderLeft: isActive ? "2px solid var(--primary)" : "2px solid transparent",
                    color: isActive ? "var(--primary)" : "#7C7C88",
                    fontSize: 12,
                    lineHeight: 1.4,
                  }}
                >
                  {screen.label}
                </button>
              );
            })}
          </div>
        );
      })}
    </div>
  );
}
