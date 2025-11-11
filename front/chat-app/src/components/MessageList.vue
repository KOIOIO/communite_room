<template>
  <div class="message-list" ref="listRef">
    <transition-group name="message-fade">
      <div v-for="(msg, index) in messages" :key="index" :class="rowClass(msg)">
        <div v-if="msg.type === 'system'" class="system-text">系统消息：{{ msg.content }}</div>
        <div v-else class="message-item" :class="msg.self ? 'item-right' : 'item-left'">
          <div class="sender" :class="msg.self ? 'sender-right' : 'sender-left'">{{ msg.from || '未知用户' }}</div>
          <div class="bubble" :class="msg.self ? 'bubble-right' : 'bubble-left'">
            <span class="content">{{ msg.content }}</span>
          </div>
        </div>
      </div>
    </transition-group>
  </div>
</template>

<script setup>
import { ref, watch, nextTick } from 'vue'

const props = defineProps({
  messages: Array
})

function rowClass(msg) {
  if (msg.type === 'system') return 'row-center'
  return msg.self ? 'row-right' : 'row-left'
}

const listRef = ref(null)
watch(
  () => props.messages?.length,
  async () => {
    await nextTick()
    const el = listRef.value
    if (el) {
      el.scrollTop = el.scrollHeight
    }
  }
)
</script>

<style scoped>
.message-list {
  flex: 1;
  padding: 15px;
  background: linear-gradient(135deg, #f9f9f9 0%, #e8e8e8 100%);
  overflow-y: scroll;
  border-radius: 10px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.row-left,
.row-right,
.row-center {
  display: flex;
  margin: 8px 0;
}

.row-left { justify-content: flex-start; }
.row-right { justify-content: flex-end; }
.row-center { justify-content: center; }

.message-item {
  display: flex;
  flex-direction: column;
  max-width: 70%;
}

.sender {
  font-size: 0.75rem;
  margin: 0 8px 4px 8px;
}
.sender-left { color: #666; align-self: flex-start; }
.sender-right { color: #0a7f3f; align-self: flex-end; }

.bubble {
  max-width: 70%;
  padding: 10px 14px;
  border-radius: 12px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  word-wrap: break-word;
}
.bubble-left {
  background: linear-gradient(135deg, #ffffff 0%, #f0f0f0 100%);
  color: #333;
  border-top-left-radius: 4px;
}
.bubble-right {
  background: linear-gradient(135deg, #00c853 0%, #00a844 100%);
  color: #fff;
  border-top-right-radius: 4px;
}

.system-text {
  color: #bbb;
  font-size: 0.9rem;
}

.message-fade-enter-active {
  transition: all 0.3s ease;
}
.message-fade-leave-active {
  transition: all 0.3s ease;
}
.message-fade-enter-from,
.message-fade-leave-to {
  opacity: 0;
  transform: translateY(10px);
}
</style>