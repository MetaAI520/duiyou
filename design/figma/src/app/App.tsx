import { useState } from "react";
import { PhoneFrame } from "./components/PhoneFrame";
import { ScreenNavigator, SCREEN_CATEGORIES } from "./components/ScreenNavigator";
import { TabBar } from "./components/TabBar";

// Onboarding
import {
  SplashScreen, LoginScreen, AgeVerificationScreen, AICompanionIntroScreen,
  AIConversationFlowScreen, PersonaRevealScreen, PersonaEditScreen, MatchUnlockedScreen,
} from "./components/screens/OnboardingScreens";

// Chat
import {
  ChatListEmptyScreen, ChatListNormalScreen, ChatListIcebreakScreen,
  ChatDetailAIScreen, ChatDetailIcebreakScreen, ChatDetailHumanScreen,
  HandshakeResultCardScreen, AIAvatarBubbleScreen, TakeoverBannerScreen,
  CircuitBreakerModalScreen, CrisisInterventionScreen, AIAssistantMenuScreen,
  MessageRecalledScreen, ImageMessageScreen,
} from "./components/screens/ChatScreens";

// Discovery
import {
  MatchRequestScreen, MatchCardScreen, MatchResultExplanationScreen,
  MatchSuccessScreen, HandshakeWaitingScreen, TopicSelectionScreen,
} from "./components/screens/DiscoveryScreens";

// Persona
import {
  PersonaOverviewScreen, PersonalityVectorScreen, PersonaTimelineScreen,
  MemoryLayersScreen, EditPersonaScreen, AIOperationLogScreen,
} from "./components/screens/PersonaScreens";

// Settings
import {
  SettingsProfileScreen, AISettingsScreen, PrivacyScreen,
  NotificationSettingsScreen, AppearanceScreen, AboutScreen,
} from "./components/screens/SettingsScreens";

// Feed
import {
  FeedAICuratedScreen, FeedTimelineScreen, FeedEmptyScreen,
  PostCreateScreen, PostDetailScreen, AICoCreateScreen,
} from "./components/screens/FeedScreens";

// Profile
import {
  ProfileOwnScreen, ProfileOthersScreen, SoulPortraitScreen,
  DigitalIdentityCardScreen, ProfileEditScreen,
} from "./components/screens/ProfileScreens";

// Memory
import {
  MemoryTimelineScreen, MemoryHighlightScreen,
  MemoryMilestoneCardScreen, MemorySearchScreen,
} from "./components/screens/MemoryScreens";

// Relationship
import {
  RelationshipDetailScreen, RelationshipGradientScreen,
  RelationshipReminderScreen, RelationshipAdviceScreen,
} from "./components/screens/RelationshipScreens";

// Notifications
import {
  NotificationCenterScreen, NotificationEmptyScreen,
  NotificationSettingsExpandedScreen,
} from "./components/screens/NotificationScreens";

// Growth
import {
  ShareCardPortraitScreen, ShareCardHighlightScreen, InviteLandingScreen,
} from "./components/screens/GrowthScreens";

type ScreenComponent = React.ComponentType<{ isDark: boolean }>;

const SCREEN_MAP: Record<string, ScreenComponent> = {
  // Onboarding
  "onboarding/splash": SplashScreen,
  "onboarding/login": LoginScreen,
  "onboarding/age-verification": AgeVerificationScreen,
  "onboarding/ai-companion-intro": AICompanionIntroScreen,
  "onboarding/ai-conversation-flow": AIConversationFlowScreen,
  "onboarding/persona-reveal": PersonaRevealScreen,
  "onboarding/persona-edit": PersonaEditScreen,
  "onboarding/match-unlocked": MatchUnlockedScreen,
  // Chat
  "chat/chat-list-empty": ChatListEmptyScreen,
  "chat/chat-list-normal": ChatListNormalScreen,
  "chat/chat-list-icebreak": ChatListIcebreakScreen,
  "chat/chat-detail-ai": ChatDetailAIScreen,
  "chat/chat-detail-icebreak": ChatDetailIcebreakScreen,
  "chat/chat-detail-human": ChatDetailHumanScreen,
  "chat/handshake-result-card": HandshakeResultCardScreen,
  "chat/ai-avatar-bubble": AIAvatarBubbleScreen,
  "chat/takeover-banner": TakeoverBannerScreen,
  "chat/circuit-breaker-modal": CircuitBreakerModalScreen,
  "chat/crisis-intervention": CrisisInterventionScreen,
  "chat/ai-assistant-menu": AIAssistantMenuScreen,
  "chat/message-recalled": MessageRecalledScreen,
  "chat/image-message": ImageMessageScreen,
  // Discovery
  "discovery/match-request": MatchRequestScreen,
  "discovery/match-card": MatchCardScreen,
  "discovery/match-result-explanation": MatchResultExplanationScreen,
  "discovery/match-success": MatchSuccessScreen,
  "discovery/handshake-waiting": HandshakeWaitingScreen,
  "discovery/topic-selection": TopicSelectionScreen,
  // Persona
  "persona/persona-overview": PersonaOverviewScreen,
  "persona/personality-vector": PersonalityVectorScreen,
  "persona/persona-timeline": PersonaTimelineScreen,
  "persona/memory-layers": MemoryLayersScreen,
  "persona/edit-persona": EditPersonaScreen,
  "persona/ai-operation-log": AIOperationLogScreen,
  // Settings
  "settings/settings-profile": SettingsProfileScreen,
  "settings/ai-settings": AISettingsScreen,
  "settings/privacy": PrivacyScreen,
  "settings/notifications": NotificationSettingsScreen,
  "settings/appearance": AppearanceScreen,
  "settings/settings-ai-log": AIOperationLogScreen,
  "settings/about": AboutScreen,
  // Feed
  "feed/feed-ai-curated": FeedAICuratedScreen,
  "feed/feed-timeline": FeedTimelineScreen,
  "feed/feed-empty": FeedEmptyScreen,
  "feed/post-create": PostCreateScreen,
  "feed/post-detail": PostDetailScreen,
  "feed/ai-co-create": AICoCreateScreen,
  // Profile
  "profile/profile-own": ProfileOwnScreen,
  "profile/profile-others": ProfileOthersScreen,
  "profile/soul-portrait": SoulPortraitScreen,
  "profile/digital-identity-card": DigitalIdentityCardScreen,
  "profile/profile-edit": ProfileEditScreen,
  // Memory
  "memory/memory-timeline": MemoryTimelineScreen,
  "memory/memory-highlight": MemoryHighlightScreen,
  "memory/memory-milestone": MemoryMilestoneCardScreen,
  "memory/memory-search": MemorySearchScreen,
  // Relationship
  "relationship/relationship-detail": RelationshipDetailScreen,
  "relationship/relationship-gradient": RelationshipGradientScreen,
  "relationship/relationship-reminder": RelationshipReminderScreen,
  "relationship/relationship-advice": RelationshipAdviceScreen,
  // Notifications
  "notifications/notification-center": NotificationCenterScreen,
  "notifications/notification-empty": NotificationEmptyScreen,
  "notifications/notification-settings": NotificationSettingsExpandedScreen,
  // Growth
  "growth/share-card-portrait": ShareCardPortraitScreen,
  "growth/share-card-highlight": ShareCardHighlightScreen,
  "growth/invite-landing": InviteLandingScreen,
};

const TAB_DEFAULT_SCREENS: Record<string, string> = {
  chat: "chat/chat-list-normal",
  discovery: "discovery/match-request",
  persona: "persona/persona-overview",
  me: "settings/settings-profile",
};

export default function App() {
  const [isDark, setIsDark] = useState(true);
  const [currentScreen, setCurrentScreen] = useState("chat/chat-list-normal");
  const [activeTab, setActiveTab] = useState("chat");
  const [sidebarOpen, setSidebarOpen] = useState(true);

  const handleSelectScreen = (id: string) => {
    setCurrentScreen(id);
    const cat = id.split("/")[0];
    if (cat === "chat" || cat === "onboarding") setActiveTab("chat");
    else if (cat === "discovery") setActiveTab("discovery");
    else if (cat === "persona" || cat === "profile" || cat === "memory" || cat === "relationship") setActiveTab("persona");
    else if (cat === "settings" || cat === "notifications" || cat === "growth" || cat === "feed") setActiveTab("me");
  };

  const handleTabChange = (tab: string) => {
    setActiveTab(tab);
    const defaultScreen = TAB_DEFAULT_SCREENS[tab];
    if (defaultScreen) setCurrentScreen(defaultScreen);
  };

  const CurrentScreen = SCREEN_MAP[currentScreen];

  const totalScreens = Object.keys(SCREEN_MAP).length;

  return (
    <div
      className={isDark ? "dark" : ""}
      style={{
        width: "100vw",
        height: "100vh",
        background: isDark ? "#070709" : "#F0F0F0",
        display: "flex",
        overflow: "hidden",
        fontFamily: "'PingFang SC', 'Noto Sans SC', 'SF Pro Text', -apple-system, sans-serif",
      }}
    >
      {/* Sidebar navigator */}
      {sidebarOpen && (
        <ScreenNavigator
          currentScreen={currentScreen}
          onSelectScreen={handleSelectScreen}
        />
      )}

      {/* Main content */}
      <div style={{ flex: 1, display: "flex", flexDirection: "column", overflow: "hidden" }}>
        {/* Top toolbar */}
        <div
          style={{
            height: 48,
            background: isDark ? "#0F0F12" : "#FFFFFF",
            borderBottom: `1px solid ${isDark ? "#1E1E25" : "#E9ECEF"}`,
            display: "flex",
            alignItems: "center",
            paddingLeft: 16,
            paddingRight: 16,
            gap: 12,
            flexShrink: 0,
          }}
        >
          {/* Toggle sidebar */}
          <button
            onClick={() => setSidebarOpen((v) => !v)}
            style={{ background: "none", border: "none", cursor: "pointer", padding: "6px 8px", borderRadius: 6, color: isDark ? "#7C7C88" : "#868E96" }}
          >
            ☰
          </button>

          {/* Brand */}
          <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
            <div style={{ width: 24, height: 24, borderRadius: 6, background: "linear-gradient(135deg, var(--primary), var(--brand-700))", display: "flex", alignItems: "center", justifyContent: "center" }}>
              <span style={{ fontSize: 12 }}>🤝</span>
            </div>
            <span style={{ fontSize: 15, fontWeight: 700, color: isDark ? "#FFFFFF" : "#212529" }}>队友 Design System</span>
          </div>

          <div style={{ flex: 1 }} />

          {/* Screen count */}
          <div style={{ borderRadius: 9999, background: isDark ? "#1E1E25" : "#F1F3F5", padding: "4px 10px" }}>
            <span style={{ fontSize: 12, color: isDark ? "#7C7C88" : "#868E96" }}>{totalScreens} screens</span>
          </div>

          {/* Dark mode toggle */}
          <button
            onClick={() => setIsDark((v) => !v)}
            style={{
              borderRadius: 9999,
              background: isDark ? "#1E1E25" : "#F1F3F5",
              border: `1px solid ${isDark ? "#2A2A33" : "#E9ECEF"}`,
              padding: "5px 12px",
              cursor: "pointer",
              display: "flex",
              alignItems: "center",
              gap: 6,
            }}
          >
            <span style={{ fontSize: 13 }}>{isDark ? "☀️" : "🌙"}</span>
            <span style={{ fontSize: 12, color: isDark ? "#D8D8E0" : "#495057" }}>{isDark ? "浅色" : "深色"}</span>
          </button>
        </div>

        {/* Phone frame area */}
        <div
          style={{
            flex: 1,
            overflow: "hidden",
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            padding: "24px",
            background: isDark
              ? "radial-gradient(ellipse at 50% 50%, #12121A 0%, #070709 100%)"
              : "radial-gradient(ellipse at 50% 50%, #E8E8F0 0%, #F0F0F0 100%)",
          }}
        >
          <PhoneFrame isDark={isDark}>
            <div style={{ height: "100%", display: "flex", flexDirection: "column", overflow: "hidden" }}>
              {/* Main screen content */}
              <div style={{ flex: 1, overflow: "hidden", position: "relative" }}>
                {CurrentScreen ? (
                  <CurrentScreen isDark={isDark} />
                ) : (
                  <div style={{ height: "100%", display: "flex", alignItems: "center", justifyContent: "center" }}>
                    <span style={{ color: isDark ? "#7C7C88" : "#868E96", fontSize: 14 }}>选择一个屏幕</span>
                  </div>
                )}
              </div>

              {/* Tab bar (only on main app screens) */}
              {!currentScreen.startsWith("onboarding/") && (
                <TabBar
                  isDark={isDark}
                  activeTab={activeTab}
                  onTabChange={handleTabChange}
                  unreadCounts={{ chat: 3, notifications: 2 }}
                />
              )}
            </div>
          </PhoneFrame>
        </div>

        {/* Bottom info bar */}
        <div
          style={{
            height: 36,
            background: isDark ? "#0F0F12" : "#FFFFFF",
            borderTop: `1px solid ${isDark ? "#1E1E25" : "#E9ECEF"}`,
            display: "flex",
            alignItems: "center",
            paddingLeft: 16,
            paddingRight: 16,
            gap: 16,
            flexShrink: 0,
          }}
        >
          <span style={{ fontSize: 11, color: isDark ? "#3A3A45" : "#ADB5BD" }}>
            当前: {currentScreen}
          </span>
          <div style={{ flex: 1 }} />
          <span style={{ fontSize: 11, color: isDark ? "#3A3A45" : "#ADB5BD" }}>
            队友 duiyou · Design System v1.0.0-r1 · iOS 375×812 · Dark mode default
          </span>
        </div>
      </div>

      {/* Quick nav buttons - category shortcuts */}
      <div
        style={{
          width: 48,
          background: isDark ? "#0F0F12" : "#FFFFFF",
          borderLeft: `1px solid ${isDark ? "#1E1E25" : "#E9ECEF"}`,
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          paddingTop: 60,
          gap: 4,
          overflowY: "auto",
        }}
      >
        {SCREEN_CATEGORIES.map((cat) => (
          <button
            key={cat.id}
            onClick={() => {
              const first = cat.screens[0];
              handleSelectScreen(`${cat.id}/${first.id}`);
            }}
            title={cat.label}
            style={{
              width: 36,
              height: 36,
              borderRadius: 8,
              background: currentScreen.startsWith(cat.id + "/") ? (isDark ? "rgba(139,92,246,0.15)" : "rgba(139,92,246,0.08)") : "transparent",
              border: "none",
              cursor: "pointer",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
              fontSize: 18,
            }}
          >
            {cat.icon}
          </button>
        ))}
      </div>
    </div>
  );
}
