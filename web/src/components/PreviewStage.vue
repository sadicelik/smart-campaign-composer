<script setup>
// What the customer receives, filled in for a sample person: the SMS on a device, or the email in an mailbox.
// The composer puts each next to the editor it previews and passes already-rendered copy, so it
// follows whichever language and A/B side is on screen.
defineProps({
  part: { type: String, required: true }, // 'sms' | 'email'
  sms: { type: String, default: '' },
  subject: { type: String, default: '' },
  body: { type: String, default: '' },
  parts: { type: Number, default: 1 }, // billed SMS parts, worst case (longest real name and city)
  person: { type: Object, required: true }, // { first_name, city }
  placeholder: Boolean, // no drafts yet
})
</script>

<template>
  <figure v-if="part === 'sms'" class="device-wrap" :class="{ placeholder }" data-test="rendered-sms">
    <div class="iphone">
      <div class="screen">
        <div class="status" aria-hidden="true">
          <span>9:41</span>
          <span class="island" />
          <span class="sys">
            <svg viewBox="0 0 17 11" width="13"><rect x="0" y="7" width="3" height="4" rx="1" /><rect x="4.5" y="5" width="3" height="6" rx="1" /><rect x="9" y="2.5" width="3" height="8.5" rx="1" /><rect x="13.5" y="0" width="3" height="11" rx="1" /></svg>
            <svg viewBox="0 0 16 12" width="12"><path d="M8 2.2c2.3 0 4.4.9 6 2.4l1.2-1.3A10.4 10.4 0 0 0 8 .4C5.2.4 2.7 1.5.8 3.3L2 4.6a8.6 8.6 0 0 1 6-2.4Zm0 3.6c1.4 0 2.6.5 3.5 1.4l1.3-1.3A6.8 6.8 0 0 0 8 4a6.8 6.8 0 0 0-4.8 1.9l1.3 1.3C5.4 6.3 6.6 5.8 8 5.8Zm0 3.6c-.5 0-1 .2-1.3.5L8 11.6l1.3-1.7c-.3-.3-.8-.5-1.3-.5Z" /></svg>
            <svg viewBox="0 0 25 12" width="19"><rect x=".5" y=".5" width="21" height="11" rx="3.5" fill="none" stroke="currentColor" opacity=".4" /><rect x="2" y="2" width="18" height="8" rx="2" /><path d="M23 4v4c.8-.3 1.3-1.1 1.3-2S23.8 4.3 23 4Z" opacity=".4" /></svg>
          </span>
        </div>
        <div class="thread-h">
          <svg class="back" viewBox="0 0 10 17" width="9" aria-hidden="true"><path d="M8.5 1.5 1.5 8.5l7 7" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" /></svg>
          <span class="avatar" aria-hidden="true">Y</span>
          <span class="contact">Your store<svg viewBox="0 0 6 10" width="5" aria-hidden="true"><path d="m1 1 4 4-4 4" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" /></svg></span>
        </div>
        <div class="thread">
          <p class="stamp">Text Message · SMS<br />Today 9:41</p>
          <p v-if="placeholder" class="msg wait">Drafts appear here</p>
          <p v-else class="msg">{{ sms }}</p>
        </div>
        <div class="compose" aria-hidden="true">
          <span class="plus"><svg viewBox="0 0 10 10" width="10"><path d="M5 1v8M1 5h8" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" /></svg></span>
          <span class="msg-bar">Text Message<svg viewBox="0 0 10 14" width="8" height="11"><rect x="3" y="1" width="4" height="8" rx="2" /><path d="M1.5 7a3.5 3.5 0 0 0 7 0M5 10.5V13" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" /></svg></span>
        </div>
        <span class="home" aria-hidden="true" />
      </div>
    </div>
    <figcaption>SMS · {{ parts > 1 ? `up to ${parts} parts` : '1 part' }}</figcaption>
  </figure>
  <figure v-else class="mailbox" :class="{ placeholder }" data-test="rendered-email">
    <div class="mail-top">
      <span class="avatar" aria-hidden="true">Y</span>
      <span><b>Your store</b><span class="to">to {{ person.first_name }}</span></span>
    </div>
    <p v-if="placeholder" class="wait">Drafts appear here</p>
    <template v-else>
      <p class="subject">{{ subject }}</p>
      <p class="body">{{ body }}</p>
    </template>
  </figure>
</template>

<style scoped>
/* An iPhone holding the SMS thread, and a mail window on the sunken tone. */
figure { margin: 0; }
p { margin: 0; }
.avatar { flex: none; display: inline-grid; place-items: center; width: 28px; height: 28px; border-radius: 50%; background: var(--accent-weak); color: var(--accent-ink); font-size: 12px; font-weight: 600; }
.device-wrap { display: grid; gap: 10px; justify-items: center; }
.device-wrap figcaption { color: var(--text-3); font: 12px var(--mono); }
/* A titanium iPhone showing the Messages thread. The device keeps its own light iOS palette in
   both themes, the way a real phone looks the same whatever the app around it does. */
.iphone { --ios-ink: #000; --ios-grey: #8E8E93; --ios-bubble: #E9E9EB; --ios-bar: #F6F6F6; --ios-blue: #0A84FF;
  width: 100%; max-width: 226px; aspect-ratio: 9 / 18.5; padding: 3px; border-radius: 42px;
  background: linear-gradient(140deg, #E4E1DB, #9C978F 38%, #D6D2CB 62%, #8E8A83);
  box-shadow: 0 1px 2px rgb(0 0 0 / .12), 0 12px 28px -8px rgb(0 0 0 / .28); font-family: -apple-system, system-ui, sans-serif; }
.screen { position: relative; height: 100%; display: flex; flex-direction: column; overflow: hidden; border: 6px solid #0B0B0C; border-radius: 39px; background: #fff; color: var(--ios-ink); }
/* As on iOS, the time and the system icons are centred in the two ears beside the island, never under it. */
.status { display: grid; grid-template-columns: minmax(0, 1fr) 58px minmax(0, 1fr); gap: 6px; align-items: center; justify-items: center; padding: 8px 6px 0; height: 26px; font-size: 11px; font-weight: 600; }
.island { width: 58px; height: 17px; margin-top: -2px; border-radius: 10px; background: #000; }
.sys { display: inline-flex; gap: 3px; align-items: center; }
.sys svg { fill: currentColor; }
.thread-h { position: relative; display: grid; justify-items: center; gap: 3px; padding: 6px 0 8px; background: var(--ios-bar); border-bottom: 1px solid #E3E3E6; }
.back { position: absolute; left: 12px; top: 16px; color: var(--ios-blue); }
.thread-h .avatar { width: 32px; height: 32px; background: var(--accent); color: #fff; font-size: 14px; font-weight: 500; }
.contact { display: inline-flex; align-items: center; gap: 3px; font-size: 10.5px; }
.contact svg { color: var(--ios-grey); }
.thread { flex: 1; display: flex; flex-direction: column; gap: 8px; padding: 10px 12px; overflow: hidden; }
.stamp { text-align: center; color: var(--ios-grey); font-size: 9.5px; line-height: 1.35; }
/* The Messages bubble with its tail: a grey curl, cut back by a patch of the screen's white. */
.msg { position: relative; align-self: flex-start; max-width: 82%; padding: 7px 11px; border-radius: 16px; background: var(--ios-bubble); color: var(--ios-ink); font-size: 12.5px; line-height: 1.35; white-space: pre-wrap; overflow-wrap: anywhere; }
.msg::before { content: ''; position: absolute; left: -6px; bottom: 0; width: 14px; height: 14px; background: var(--ios-bubble); border-bottom-right-radius: 12px 10px; }
.msg::after { content: ''; position: absolute; left: -10px; bottom: 0; width: 10px; height: 14px; background: #fff; border-bottom-right-radius: 8px; }
.compose { display: flex; align-items: center; gap: 6px; padding: 6px 10px 4px; }
.plus { flex: none; display: inline-grid; place-items: center; width: 24px; height: 24px; border-radius: 50%; background: #EDEDF0; color: var(--ios-grey); }
.msg-bar { flex: 1; display: flex; justify-content: space-between; align-items: center; height: 24px; padding: 0 9px; border: 1px solid #D1D1D6; border-radius: 12px; color: #B4B4B9; font-size: 10.5px; }
.msg-bar svg { flex: none; fill: var(--ios-grey); color: var(--ios-grey); }
.home { width: 76px; height: 4px; margin: 4px auto 6px; border-radius: 2px; background: #000; }
.mailbox { background: var(--sunken); border-radius: var(--r2); padding: 14px 16px; display: grid; gap: 8px; align-content: start; }
.mail-top { display: flex; gap: 10px; align-items: center; font-size: 13px; padding-bottom: 10px; border-bottom: 1px solid var(--line); }
.mail-top b { display: block; font-weight: 600; }
.to { display: block; color: var(--text-3); font-size: 12px; }
.subject { font-size: 15px; font-weight: 600; line-height: 1.35; text-wrap: pretty; }
.body { white-space: pre-wrap; font-size: 13.5px; line-height: 1.55; max-height: 280px; overflow: auto; color: var(--text-2); }
.wait { color: var(--text-3); font-size: 13px; }
.placeholder .msg.wait { color: var(--ios-grey); }
</style>
