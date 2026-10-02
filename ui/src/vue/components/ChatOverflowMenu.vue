<!--
  Desktop keeps workspace actions and the VM link (outside workspace mode) in
  the header; mobile puts
  them, with Edit File and the command menu, in a row of icons atop this menu.
  Settings live in shared composables/services; conversation actions emit
  events for ChatInterface to wire to its existing handlers.
-->
<template>
  <div class="chat-workspace-actions">
    <button
      v-if="gitActions"
      type="button"
      class="btn-icon chat-workspace-action"
      :aria-label="t('diffs')"
      :title="`${t('diffs')} (${menuShortcutLabel('diffs')})`"
      @click="onDiffs"
    >
      <WorkspaceActionIcon action="diffs" />
    </button>
    <button
      v-if="gitActions"
      type="button"
      class="btn-icon chat-workspace-action"
      :aria-label="t('gitGraph')"
      :title="`${t('gitGraph')} (${menuShortcutLabel('gitGraph')})`"
      @click="onGitGraph"
    >
      <WorkspaceActionIcon action="gitGraph" />
    </button>
    <button
      type="button"
      class="btn-icon chat-workspace-action"
      :aria-label="t('terminal')"
      :title="`${t('terminal')} (${menuShortcutLabel('terminal')})`"
      @click="onTerminal"
    >
      <WorkspaceActionIcon action="terminal" />
    </button>
    <span v-if="vmLink" class="chat-workspace-divider" aria-hidden="true" />
    <a
      v-if="vmLink"
      class="btn-icon chat-workspace-action"
      :href="vmLink.url"
      :aria-label="vmLink.title"
      :title="vmLink.title"
      target="_blank"
      rel="noopener noreferrer"
    >
      <WorkspaceActionIcon action="openLink" />
    </a>
  </div>
  <slot />
  <div class="chat-overflow-menu-wrapper">
    <Button
      ref="triggerRef"
      class="btn-icon"
      text
      severity="secondary"
      :aria-label="t('moreOptions')"
      aria-haspopup="true"
      :aria-expanded="open"
      @click="toggle"
    >
      <OverflowDotsIcon />
      <span v-if="hasUpdate" class="version-update-dot" />
    </Button>

    <Popover
      ref="popoverRef"
      :pt="{ root: { class: 'chat-overflow-popover' }, content: { class: 'overflow-menu-panel' } }"
      @show="open = true"
      @hide="open = false"
    >
      <div class="overflow-menu-toolbar hide-on-desktop">
        <button
          v-for="action in toolbarActions"
          :key="action.icon"
          type="button"
          class="overflow-toolbar-action"
          :aria-label="action.label"
          :title="action.label"
          @click="action.run"
        >
          <WorkspaceActionIcon :action="action.icon" />
        </button>
      </div>
      <button class="overflow-menu-item overflow-desktop-action" @click="onCommandPalette">
        <WorkspaceActionIcon action="commandPalette" class="chat-menu-icon" />
        {{ t("commandMenu") }}
        <span class="overflow-menu-shortcut hide-on-mobile"
          ><kbd>{{ menuShortcutLabel("commandPalette") }}</kbd></span
        >
      </button>
      <button
        v-for="(link, index) in menuLinks"
        :key="index"
        class="overflow-menu-item"
        @click="onExternalLink(link.url)"
      >
        <svg
          v-if="link.icon_svg"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
          class="chat-menu-icon"
        >
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            :stroke-width="2"
            :d="link.icon_svg"
          />
        </svg>
        <WorkspaceActionIcon v-else action="openLink" class="chat-menu-icon" />
        {{ link.title }}
      </button>
      <div class="overflow-menu-divider" />
      <button class="overflow-menu-item overflow-desktop-action" @click="onEditFile">
        <WorkspaceActionIcon action="editFile" class="chat-menu-icon" />
        {{ t("editFile") }}
        <span class="overflow-menu-shortcut hide-on-mobile"
          ><kbd>{{ menuShortcutLabel("editFile") }}</kbd></span
        >
      </button>
      <slot name="models" :hide="hide" />
      <button v-if="showDirectory" class="overflow-menu-item" @click="onDirectory">
        <i class="pi pi-folder chat-menu-icon" aria-hidden="true" />
        {{ t("directory") }}
        <span class="overflow-menu-cwd ellipsize-start" :title="cwd"
          ><bdi>{{ tildifyPath(cwd) }}</bdi></span
        >
      </button>
      <button v-if="canExport" class="overflow-menu-item" @click="onExport">
        <i class="pi pi-download chat-menu-icon" aria-hidden="true" />
        {{ t("exportConversation") }}
        <span class="overflow-menu-shortcut hide-on-mobile"
          ><kbd>{{ menuShortcutLabel("export") }}</kbd></span
        >
      </button>
      <button
        v-if="canMarkUnread"
        class="overflow-menu-item"
        data-testid="mark-unread"
        @click="onMarkUnread"
      >
        <i class="pi pi-envelope chat-menu-icon" aria-hidden="true" />
        {{ t("markUnread") }}
      </button>
      <button
        v-if="canArchive"
        class="overflow-menu-item"
        :title="archiveNote || undefined"
        @click="onArchive"
      >
        <i class="pi pi-inbox chat-menu-icon" aria-hidden="true" />
        {{ archiveNote ? "Archive and delete VM" : t("archiveConversation") }}
        <span class="overflow-menu-shortcut hide-on-mobile"
          ><kbd>{{ menuShortcutLabel("archive") }}</kbd></span
        >
      </button>
      <div class="overflow-menu-divider" />
      <div class="subscriptions-menu-section">
        <button class="overflow-menu-item subscriptions-menu-header" @click="toggleSubscriptions">
          <i class="pi pi-key chat-menu-icon" aria-hidden="true" />
          <span>Subscription accounts</span>
          <span class="subscriptions-menu-chevron">{{ subscriptionsExpanded ? "▾" : "▸" }}</span>
        </button>
        <div v-if="subscriptionsExpanded" class="subscriptions-menu-body">
          <div v-if="subscriptionError" class="subscriptions-menu-error">
            {{ subscriptionError }}
          </div>
          <div v-if="!subscriptions && !subscriptionError" class="subscriptions-menu-muted">
            Loading…
          </div>
          <div
            v-for="provider in subscriptionProviders"
            :key="provider.id"
            class="subscriptions-menu-provider"
          >
            <div class="subscriptions-menu-provider-row">
              <div>
                <div class="subscriptions-menu-provider-name">{{ provider.label }}</div>
                <div
                  :class="[
                    'subscriptions-menu-status',
                    subscriptions?.providers[provider.id]?.logged_in
                      ? 'subscriptions-menu-status-ok'
                      : '',
                  ]"
                >
                  {{ subscriptions?.providers[provider.id]?.status || "Unknown" }}
                </div>
                <div
                  v-if="subscriptions?.providers[provider.id]?.fleet"
                  class="subscriptions-menu-muted"
                >
                  Fleet: {{ subscriptions?.providers[provider.id]?.fleet }}
                </div>
                <div
                  v-else-if="subscriptions?.providers[provider.id]?.fallback"
                  class="subscriptions-menu-muted"
                >
                  Models for this provider are currently served by
                  {{ subscriptions?.providers[provider.id]?.fallback }}.
                </div>
              </div>
              <button
                v-if="
                  subscriptions?.providers[provider.id]?.logged_in && !isFleetFollower(provider.id)
                "
                class="subscriptions-menu-small-btn"
                :disabled="subscriptionBusy !== null"
                @click="logoutSubscription(provider.id)"
              >
                Logout
              </button>
              <button
                v-else
                class="subscriptions-menu-small-btn subscriptions-menu-primary-btn"
                :disabled="subscriptionBusy !== null"
                @click="startSubscriptionLogin(provider.id)"
              >
                {{ isFleetFollower(provider.id) ? "Take over" : "Login" }}
              </button>
            </div>

            <div v-if="isFleetFollower(provider.id)" class="subscriptions-menu-muted">
              Take over logs in here and moves ownership of this subscription from
              {{ subscriptions?.providers[provider.id]?.fleet_owner }} to this node.
            </div>
            <div class="subscriptions-menu-muted">
              <template v-if="provider.id === 'kimi'">
                Kimi sign-in uses a third-party OAuth client integration.
              </template>
              <template v-else>
                Unofficial {{ provider.label }} subscription access is undocumented and may violate
                provider terms.
              </template>
            </div>

            <div
              v-if="
                subscriptionLogin?.provider === provider.id &&
                (provider.id === 'openai' || provider.id === 'kimi')
              "
              class="subscriptions-login-box"
            >
              <div>Open this URL and enter the code:</div>
              <a
                :href="subscriptionLogin.session.verification_url"
                target="_blank"
                rel="noopener noreferrer"
              >
                {{ subscriptionLogin.session.verification_url }}
              </a>
              <div class="subscriptions-login-code">{{ subscriptionLogin.session.user_code }}</div>
              <button
                class="subscriptions-menu-small-btn subscriptions-menu-primary-btn"
                :disabled="subscriptionLogin.polling || subscriptionBusy !== null"
                @click="pollDeviceLogin"
              >
                I approved it
              </button>
            </div>

            <div
              v-if="subscriptionLogin?.provider === 'anthropic' && provider.id === 'anthropic'"
              class="subscriptions-login-box"
            >
              <div>Paste the authorization code from Anthropic:</div>
              <textarea
                v-model="subscriptionLogin.code"
                class="subscriptions-code-input"
                rows="2"
              />
              <button
                class="subscriptions-menu-small-btn subscriptions-menu-primary-btn"
                :disabled="!subscriptionLogin.code.trim() || subscriptionBusy !== null"
                @click="completeAnthropicLogin"
              >
                Complete login
              </button>
            </div>
          </div>
        </div>
      </div>

      <div class="overflow-menu-divider" />
      <button class="overflow-menu-item" @click="onEditAgentsMd">
        <i class="pi pi-pencil chat-menu-icon" aria-hidden="true" />
        {{ t("editUserAgentsMd") }}
        <span class="overflow-menu-shortcut hide-on-mobile"
          ><kbd>{{ menuShortcutLabel("editAgentsMd") }}</kbd></span
        >
      </button>
      <button class="overflow-menu-item" @click="onMcpServers">
        <i class="pi pi-server chat-menu-icon" aria-hidden="true" />
        {{ t("mcpServers") }}
      </button>

      <!-- Drag it to the bookmarks bar, or click for the modal. -->
      <a
        class="overflow-menu-item"
        :href="bookmarkletLink"
        aria-haspopup="dialog"
        data-testid="bookmarklet-menu-item"
        @click.prevent="onBookmarklet"
        @keydown.space.prevent="onBookmarklet"
      >
        <i class="pi pi-bookmark chat-menu-icon" aria-hidden="true" />
        {{ t("bookmarklet") }}
      </a>
      <div class="overflow-menu-divider" />
      <div class="overflow-quick-controls">
        <div
          class="overflow-quick-control"
          data-testid="conversation-view-toggle"
          role="group"
          :aria-label="t('brevity')"
          :aria-keyshortcuts="menuShortcutAriaKeys('brevity')"
        >
          <span class="overflow-quick-label">{{ t("brevity") }}</span>
          <div class="overflow-choice-options">
            <button
              type="button"
              class="overflow-choice-option"
              :class="{ 'is-selected': conversationViewMode === 'all' }"
              :aria-label="t('seeAllMessages')"
              :aria-pressed="conversationViewMode === 'all'"
              :title="t('seeAllMessages')"
              @click="setConversationViewMode('all')"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" aria-hidden="true">
                <path d="M8 6h12M8 12h12M8 18h12" stroke-linecap="round" />
                <circle cx="4" cy="6" r="1.4" fill="currentColor" stroke="none" />
                <circle cx="4" cy="12" r="1.4" fill="currentColor" stroke="none" />
                <circle cx="4" cy="18" r="1.4" fill="currentColor" stroke="none" />
              </svg>
            </button>
            <button
              v-if="messageUser"
              type="button"
              class="overflow-choice-option"
              :class="{ 'is-selected': conversationViewMode === 'brief' }"
              :aria-label="t('seeChatOnly')"
              :aria-pressed="conversationViewMode === 'brief'"
              :title="t('seeChatOnly')"
              data-testid="conversation-view-brief"
              @click="setConversationViewMode('brief')"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" aria-hidden="true">
                <path
                  d="M4 6.5A2.5 2.5 0 0 1 6.5 4h11A2.5 2.5 0 0 1 20 6.5v7a2.5 2.5 0 0 1-2.5 2.5H10l-4 4v-4h0.5A2.5 2.5 0 0 1 4 13.5z"
                  stroke-linejoin="round"
                />
              </svg>
            </button>
            <button
              v-else
              type="button"
              class="overflow-choice-option"
              :class="{ 'is-selected': conversationViewMode === 'end-of-turn' }"
              :aria-label="t('seeEndOfTurnMessagesOnly')"
              :aria-pressed="conversationViewMode === 'end-of-turn'"
              :title="t('seeEndOfTurnMessagesOnly')"
              @click="setConversationViewMode('end-of-turn')"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" aria-hidden="true">
                <path d="M8 7h12M8 17h12" stroke-linecap="round" />
                <circle cx="4" cy="7" r="1.4" fill="currentColor" stroke="none" />
                <path d="m2.7 17 1.1 1.1 2.3-2.5" stroke-linecap="round" stroke-linejoin="round" />
              </svg>
            </button>
          </div>
          <kbd class="hide-on-mobile">{{ menuShortcutLabel("brevity") }}</kbd>
        </div>

        <div
          class="overflow-quick-control"
          data-testid="theme-cycle"
          role="group"
          :aria-label="t('look')"
        >
          <span class="overflow-quick-label">{{ t("look") }}</span>
          <div class="overflow-choice-options">
            <button
              v-for="choice in themeOrder"
              :key="choice"
              type="button"
              class="overflow-choice-option"
              :class="{ 'is-selected': theme === choice }"
              :aria-label="t(choice)"
              :aria-pressed="theme === choice"
              :title="t(choice)"
              @click="setTheme(choice)"
            >
              <i :class="['pi', themeIconFor(choice)]" aria-hidden="true" />
            </button>
          </div>
        </div>

        <div
          v-if="notificationSupported"
          class="overflow-quick-control"
          data-testid="notification-toggle"
          role="group"
          :aria-label="t('notifications')"
        >
          <span class="overflow-quick-label">{{ t("notifications") }}</span>
          <div class="overflow-choice-options">
            <button
              type="button"
              class="overflow-choice-option"
              :class="{ 'is-selected': !notifEnabled }"
              :aria-label="t('disableNotifications')"
              :aria-pressed="!notifEnabled"
              :title="t('disableNotifications')"
              @click="setNotifications(false)"
            >
              <i class="pi pi-bell-slash" aria-hidden="true" />
            </button>
            <button
              type="button"
              class="overflow-choice-option"
              :class="{ 'is-selected': notifEnabled }"
              :disabled="notifBlocked && !notifEnabled"
              :aria-label="
                notifBlocked && !notifEnabled ? t('blockedByBrowser') : t('enableNotifications')
              "
              :aria-pressed="notifEnabled"
              :title="
                notifBlocked && !notifEnabled ? t('blockedByBrowser') : t('enableNotifications')
              "
              @click="setNotifications(true)"
            >
              <i class="pi pi-bell" aria-hidden="true" />
            </button>
          </div>
        </div>
      </div>
      <button class="overflow-menu-item" aria-haspopup="dialog" @click="onLanguagePicker">
        <i class="pi pi-globe chat-menu-icon" aria-hidden="true" />
        {{ t("switchLanguage") }}
        <span class="overflow-menu-language">{{ currentLanguage.label }}</span>
      </button>
      <button class="overflow-menu-item" @click="onCheckVersion">
        <i class="pi pi-refresh chat-menu-icon" aria-hidden="true" />
        {{ t("checkForNewVersion") }}
        <span v-if="hasUpdate" class="version-menu-dot" />
        <span class="overflow-menu-shortcut hide-on-mobile"
          ><kbd>{{ menuShortcutLabel("checkVersion") }}</kbd></span
        >
      </button>
    </Popover>

    <Modal
      :is-open="languagePickerOpen"
      :title="t('switchLanguage')"
      class-name="language-picker-modal"
      @close="languagePickerOpen = false"
    >
      <div
        ref="languageOptionsRef"
        class="language-picker-options"
        role="group"
        :aria-label="t('language')"
      >
        <button
          v-for="option in languageOptions"
          :key="option.locale"
          type="button"
          class="language-picker-option"
          :aria-pressed="locale === option.locale"
          @click="onLangChange(option.locale)"
        >
          <span class="language-dropdown-flag" aria-hidden="true">{{ option.flag }}</span>
          <span>{{ option.label }}</span>
          <i
            v-if="locale === option.locale"
            class="pi pi-check language-picker-check"
            aria-hidden="true"
          />
        </button>
      </div>
    </Modal>
    <BookmarkletModal
      :is-open="bookmarkletOpen"
      :href="bookmarkletLink"
      @close="bookmarkletOpen = false"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, toRef } from "vue";
import Popover from "primevue/popover";
import Button from "primevue/button";
import Modal from "./Modal.vue";
import BookmarkletModal from "./BookmarkletModal.vue";
import OverflowDotsIcon from "./OverflowDotsIcon.vue";
import WorkspaceActionIcon, { type WorkspaceAction } from "./WorkspaceActionIcon.vue";
import {
  api,
  type SubscriptionLoginStart,
  type SubscriptionProvider,
  type SubscriptionsStatus,
} from "../../services/api";
import type { Link } from "../../types";
import type { Locale } from "../../i18n/types";
import { useI18n } from "../composables/i18n";
import { bookmarkletHref } from "../../bookmarklet/href";
import { BOOKMARKLET_SOURCE } from "../../bookmarklet/source";
import { useConversationView } from "../composables/conversationView";
import { menuShortcutAriaKeys, menuShortcutLabel } from "../../utils/menuShortcuts";
import { tildifyPath } from "../../utils/tildify";
import { workspaceMode } from "../../utils/workspaceMode";
import { type ThemeMode, getStoredTheme, setStoredTheme, applyTheme } from "../../services/theme";
import {
  isChannelEnabled,
  setChannelEnabled,
  getBrowserNotificationState,
  requestBrowserNotificationPermission,
} from "../../services/notifications";

const props = defineProps<{
  // Offer the diff viewer and git graph.
  gitActions: boolean;
  showDirectory: boolean;
  cwd: string;
  links: Link[];
  canArchive: boolean;
  canMarkUnread: boolean;
  /** For a conversation on its own VM: archiving deletes the VM. */
  archiveNote: string;
  canExport: boolean;
  hasUpdate: boolean;
  // The conversation has the message_user tool: offer the brief (chat only)
  // view instead of end-of-turn.
  messageUser: boolean;
}>();

const emit = defineEmits<{
  (e: "open-command-palette"): void;
  (e: "open-directory-picker"): void;
  (e: "open-diffs"): void;
  (e: "open-git-graph"): void;
  (e: "open-terminal"): void;
  (e: "open-external-link", url: string): void;
  (e: "archive"): void;
  (e: "mark-unread"): void;
  (e: "export"): void;
  (e: "edit-agents-md"): void;
  (e: "edit-file"): void;
  (e: "open-mcp-servers"): void;

  (e: "check-version"): void;
  (e: "models-changed"): void;
}>();

const { t, locale, setLocale } = useI18n();
const { conversationViewMode, setConversationViewMode } = useConversationView(
  toRef(props, "messageUser"),
);

const triggerRef = ref<{ $el: HTMLButtonElement } | null>(null);
const popoverRef = ref<InstanceType<typeof Popover> | null>(null);
const open = ref(false);

function toggle(event: MouseEvent) {
  popoverRef.value?.toggle(event);
}
function hide() {
  popoverRef.value?.hide();
}

// Each action emits its event, then closes the Popover. Kept as explicit
// one-liners (rather than a union-typed helper) so defineEmits' per-event
// overloads type-check cleanly.
const onCommandPalette = () => (emit("open-command-palette"), hide());
const onDirectory = () => (emit("open-directory-picker"), hide());
const onDiffs = () => (emit("open-diffs"), hide());
const onGitGraph = () => (emit("open-git-graph"), hide());
const onTerminal = () => (emit("open-terminal"), hide());
const onArchive = () => (emit("archive"), hide());
const onMarkUnread = () => (emit("mark-unread"), hide());
const onExport = () => (emit("export"), hide());
const onEditAgentsMd = () => (emit("edit-agents-md"), hide());
const onEditFile = () => (emit("edit-file"), hide());
const onMcpServers = () => (emit("open-mcp-servers"), hide());
const onCheckVersion = () => (emit("check-version"), hide());
const bookmarkletLink = bookmarkletHref(BOOKMARKLET_SOURCE, location.origin);
const bookmarkletOpen = ref(false);
function onBookmarklet() {
  hide();
  triggerRef.value?.$el.focus();
  bookmarkletOpen.value = true;
}
function onExternalLink(url: string) {
  emit("open-external-link", url);
  hide();
}

// The server's VM link is named after the hostname; don't promote other links.
// Workspace mode shows a task's pages as tabs in its title row, so the host's
// link stays in the menu there.
const vmLink = computed(() =>
  workspaceMode
    ? undefined
    : props.links.find((link) => link.title === window.__SHELLEY_INIT__?.hostname),
);
const menuLinks = computed(() => props.links.filter((link) => link !== vmLink.value));

// Mobile's icon row: the desktop header's workspace actions, plus the menu
// rows it can spare.
type ToolbarAction = {
  icon: WorkspaceAction;
  label: string;
  run: () => void;
};
const toolbarActions = computed(() => {
  const actions: ToolbarAction[] = [];
  if (props.gitActions) {
    actions.push({ icon: "diffs", label: t("diffs"), run: onDiffs });
    actions.push({ icon: "gitGraph", label: t("gitGraph"), run: onGitGraph });
  }
  actions.push({ icon: "terminal", label: t("terminal"), run: onTerminal });
  actions.push({ icon: "editFile", label: t("editFile"), run: onEditFile });
  actions.push({ icon: "commandPalette", label: t("commandMenu"), run: onCommandPalette });
  const vm = vmLink.value;
  if (vm) actions.push({ icon: "openLink", label: vm.title, run: () => onExternalLink(vm.url) });
  return actions;
});

const subscriptionProviders: Array<{ id: SubscriptionProvider; label: string }> = [
  { id: "anthropic", label: "Anthropic" },
  { id: "openai", label: "OpenAI" },
  { id: "kimi", label: "Kimi" },
];
const subscriptionsExpanded = ref(false);
const subscriptions = ref<SubscriptionsStatus | null>(null);
const subscriptionBusy = ref<SubscriptionProvider | null>(null);
const subscriptionError = ref<string | null>(null);
const subscriptionLogin = ref<{
  provider: SubscriptionProvider;
  session: SubscriptionLoginStart;
  code: string;
  polling: boolean;
} | null>(null);

async function refreshSubscriptions() {
  subscriptions.value = await api.getSubscriptions();
}

async function toggleSubscriptions() {
  subscriptionsExpanded.value = !subscriptionsExpanded.value;
  if (!subscriptionsExpanded.value || subscriptions.value) return;
  subscriptionError.value = null;
  try {
    await refreshSubscriptions();
  } catch (err) {
    subscriptionError.value = err instanceof Error ? err.message : String(err);
  }
}

async function refreshAfterSubscriptionChange() {
  await refreshSubscriptions();
  emit("models-changed");
}

/** True when another fleet node owns this credential; logging in here takes it over. */
function isFleetFollower(provider: SubscriptionProvider): boolean {
  return !!subscriptions.value?.providers[provider]?.fleet_owner;
}

async function logoutSubscription(provider: SubscriptionProvider) {
  subscriptionBusy.value = provider;
  subscriptionError.value = null;
  try {
    await api.logoutSubscription(provider);
    if (subscriptionLogin.value?.provider === provider) subscriptionLogin.value = null;
    await refreshAfterSubscriptionChange();
  } catch (err) {
    subscriptionError.value = err instanceof Error ? err.message : String(err);
  } finally {
    subscriptionBusy.value = null;
  }
}

async function startSubscriptionLogin(provider: SubscriptionProvider) {
  subscriptionBusy.value = provider;
  subscriptionError.value = null;
  try {
    const session = await api.startSubscriptionLogin(provider);
    subscriptionLogin.value = { provider, session, code: "", polling: false };
    if (provider === "anthropic" && session.authorize_url) {
      window.open(session.authorize_url, "_blank", "noopener");
    }
  } catch (err) {
    subscriptionError.value = err instanceof Error ? err.message : String(err);
  } finally {
    subscriptionBusy.value = null;
  }
}

async function pollDeviceLogin() {
  const login = subscriptionLogin.value;
  if (!login || login.provider === "anthropic") return;
  login.polling = true;
  subscriptionBusy.value = login.provider;
  subscriptionError.value = null;
  try {
    const result = await api.pollDeviceSubscriptionLogin(login.provider, login.session.session_id);
    if (result.done) {
      subscriptionLogin.value = null;
      await refreshAfterSubscriptionChange();
    } else {
      subscriptionError.value =
        "Sign-in is not complete yet. Approve in the browser, then wait a few seconds and try again.";
    }
  } catch (err) {
    subscriptionError.value = err instanceof Error ? err.message : String(err);
  } finally {
    subscriptionBusy.value = null;
    login.polling = false;
  }
}

async function completeAnthropicLogin() {
  if (!subscriptionLogin.value || subscriptionLogin.value.provider !== "anthropic") return;
  subscriptionBusy.value = "anthropic";
  subscriptionError.value = null;
  try {
    await api.completeAnthropicSubscriptionLogin(
      subscriptionLogin.value.session.session_id,
      subscriptionLogin.value.code,
    );
    subscriptionLogin.value = null;
    await refreshAfterSubscriptionChange();
  } catch (err) {
    subscriptionError.value = err instanceof Error ? err.message : String(err);
  } finally {
    subscriptionBusy.value = null;
  }
}

const notificationSupported = typeof Notification !== "undefined";

// ---- Theme ----
const theme = ref<ThemeMode>(getStoredTheme());
const themeOrder: ThemeMode[] = ["system", "light", "dark"];
function themeIconFor(mode: ThemeMode): string {
  if (mode === "light") return "pi-sun";
  if (mode === "dark") return "pi-moon";
  return "pi-desktop";
}
function setTheme(mode: ThemeMode) {
  theme.value = mode;
  setStoredTheme(mode);
  applyTheme(mode);
}

// ---- Browser notifications (on / off) ----
const notifEnabled = ref<boolean>(isChannelEnabled("browser"));
const notifBlocked = ref(getBrowserNotificationState() === "denied");
async function setNotifications(enabled: boolean) {
  if (enabled === notifEnabled.value) return;
  if (!enabled) {
    setChannelEnabled("browser", false);
    notifEnabled.value = false;
    return;
  }
  notifEnabled.value = await requestBrowserNotificationPermission();
  notifBlocked.value = getBrowserNotificationState() === "denied";
}

// ---- Language picker ----
interface LanguageOption {
  locale: Locale;
  flag: string;
  label: string;
}
const languageOptions: LanguageOption[] = [
  { locale: "en", flag: "\uD83C\uDDFA\uD83C\uDDF8", label: "English" },
  { locale: "ja", flag: "\uD83C\uDDEF\uD83C\uDDF5", label: "\u65E5\u672C\u8A9E" },
  { locale: "fr", flag: "\uD83C\uDDEB\uD83C\uDDF7", label: "Fran\u00E7ais" },
  {
    locale: "ru",
    flag: "\uD83C\uDDF7\uD83C\uDDFA",
    label: "\u0420\u0443\u0441\u0441\u043A\u0438\u0439",
  },
  { locale: "es", flag: "\uD83C\uDDEA\uD83C\uDDF8", label: "Espa\u00F1ol" },
  { locale: "zh-CN", flag: "\uD83C\uDDE8\uD83C\uDDF3", label: "\u7B80\u4F53\u4E2D\u6587" },
  { locale: "zh-TW", flag: "\uD83C\uDDF9\uD83C\uDDFC", label: "\u7E41\u9AD4\u4E2D\u6587" },
  { locale: "vi", flag: "\uD83C\uDDFB\uD83C\uDDF3", label: "Ti\u1EBFng Vi\u1EC7t" },
  { locale: "upgoer5", flag: "\uD83D\uDE80", label: "Up-Goer Five" },
];
const currentLanguage = computed(() => languageOptions.find((o) => o.locale === locale.value)!);
const languagePickerOpen = ref(false);
const languageOptionsRef = ref<HTMLDivElement | null>(null);

async function onLanguagePicker() {
  hide();
  // The menu item disappears, so let the dialog restore focus to the menu trigger.
  triggerRef.value?.$el.focus();
  languagePickerOpen.value = true;
  await nextTick();
  languageOptionsRef.value?.querySelector<HTMLButtonElement>('[aria-pressed="true"]')?.focus();
}
function onLangChange(l: Locale) {
  setLocale(l);
  languagePickerOpen.value = false;
}
</script>
