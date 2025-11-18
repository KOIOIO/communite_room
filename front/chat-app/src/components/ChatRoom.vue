<template>
  <div class="container">
    <h1 class="title">皮外交易场所</h1>
    <div v-if="!connected" class="login-panel" style="margin-bottom: 12px;">
      <input
        v-model="uname"
        placeholder="请输入用户名"
        class="input-message"
        style="width: 60%; height: 36px;"
      />
      <div style="margin-top: 10px;">
        <button @click="connect" class="send-button">确定</button>
      </div>
    </div>

    <div v-else>
      <div class="chat-wrapper">
        <UserList :users="users" />
        <MessageList :messages="messages" />
      </div>
      <textarea
          v-model="msg"
          @keydown.enter.prevent="send"
          placeholder="输入消息..."
          class="input-message"
      />
      <button @click="send" class="send-button">发送</button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { uuid } from '../utils/uuid'
import UserList from './UserList.vue'
import MessageList from './MessageList.vue'

const uname = ref('user' + uuid())
const users = ref([])
const messages = ref([])
const msg = ref('')
let ws
const connected = ref(false)

function connect() {
  const name = uname.value.trim()
  if (!name) {
    messages.value.push('系统消息：请输入用户名')
    return
  }
  if (ws && (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING)) {
    connected.value = true
    return
  }

  const wsProtocol = window.location.protocol === 'https:' ? 'wss' : 'ws'
  ws = new WebSocket(`${wsProtocol}://${window.location.host}/ws`)
  try { localStorage.setItem('chat_uname', name) } catch {}
  connected.value = true

  ws.onopen = () => {
    messages.value.push({ type: 'system', content: '建立连接成功' })
  }

  ws.onmessage = (e) => {
    try {
      const data = JSON.parse(e.data)
      console.log('接收到的消息:', data)
      switch (data.type) {
        case 'system':
          messages.value.push({ type: 'system', content: data.content })
          break
        case 'user':
          messages.value.push({ type: 'user', from: data.from, content: data.content, self: data.from === uname.value })
          break
        case 'handshake':
          ws.send(JSON.stringify({ type: 'login', content: uname.value }))
          break
        case 'login':
        case 'logout':
          users.value = data.user_list
          const action = data.type === 'login' ? '上线' : '下线'
          messages.value.push({ type: 'system', content: `${data.content} 已${action}` })
          break
      }
    } catch (error) {
      console.error('解析消息出错:', error)
    }
  }

  ws.onerror = () => {
    messages.value.push({ type: 'system', content: '出错了,请退出重试.' })
  }
}

function send() {
  if (!msg.value.trim()) return
  const content = msg.value.trim()
  ws.send(JSON.stringify({ type: 'user', from: uname.value, content }))
  msg.value = ''
}
</script>

<style scoped>
.container {
  width: 800px;
  margin: 50px auto;
  background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
  border-radius: 20px;
  padding: 20px;
  box-shadow: 0 15px 30px rgba(0, 0, 0, 0.1);
  text-align: center;
  animation: fadeIn 0.5s ease-out;
}

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(-20px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.title {
  background: linear-gradient(45deg, #007aff, #005fdb);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  font-size: 2.5rem;
  margin-bottom: 20px;
}

.chat-wrapper {
  display: flex;
  border: 1px solid rgba(204, 204, 204, 0.5);
  height: 300px;
  margin-bottom: 15px;
  border-radius: 12px;
  overflow: hidden;
  background: rgba(255, 255, 255, 0.8);
  box-shadow: 0 5px 15px rgba(0, 0, 0, 0.05);
}

.input-message {
  width: 90%;
  padding: 10px;
  border-radius: 10px;
  border: 1px solid rgba(204, 204, 204, 0.5);
  resize: none;
  background: rgba(255, 255, 255, 0.8);
  transition: border-color 0.3s ease, box-shadow 0.3s ease;
  color: #333;
}

.input-message:focus {
  outline: none;
  border-color: #007aff;
  box-shadow: 0 0 5px rgba(0, 122, 255, 0.5);
}

.send-button {
  margin-top: 10px;
  padding: 10px 20px;
  background: linear-gradient(45deg, #007aff, #005fdb);
  color: white;
  border: none;
  border-radius: 10px;
  cursor: pointer;
  transition: transform 0.3s ease, box-shadow 0.3s ease;
}

.send-button:hover {
  transform: translateY(-2px);
  box-shadow: 0 5px 10px rgba(0, 95, 219, 0.3);
}
</style>

《》
onMounted(() => {
  try {
    const saved = localStorage.getItem('chat_uname')
    if (saved && saved.trim()) {
      uname.value = saved.trim()
    }
  } catch {}
})