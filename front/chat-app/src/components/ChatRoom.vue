<template>
  <div class="container">
    <h1>🍏 Apple 风格聊天室</h1>
    <div class="chat-wrapper">
      <UserList :users="users" />
      <MessageList :messages="messages" />
    </div>
    <textarea v-model="msg" @keydown.enter.prevent="send" placeholder="输入消息..." />
    <button @click="send">发送</button>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { uuid } from '../utils/uuid'
import UserList from './UserList.vue'
import MessageList from './MessageList.vue'

const uname = prompt('请输入用户名', 'user' + uuid())
const users = ref([])
const messages = ref([])
const msg = ref('')
let ws

onMounted(() => {
  ws = new WebSocket('ws://127.0.0.1:8080/ws')

  ws.onopen = () => {
    messages.value.push('系统消息：建立连接成功')
  }

  ws.onmessage = (e) => {
    const data = JSON.parse(e.data)
    switch (data.type) {
      case 'system':
        messages.value.push('系统消息: ' + data.content)
        break
      case 'user':
        messages.value.push(data.from + ': ' + data.content)
        break
      case 'handshake':
        ws.send(JSON.stringify({ type: 'login', content: uname }))
        break
      case 'login':
      case 'logout':
        users.value = data.user_list
        const action = data.type === 'login' ? '上线' : '下线'
        messages.value.push(`系统消息: ${data.content} 已${action}`)
        break
    }
  }

  ws.onerror = () => {
    messages.value.push('系统消息 : 出错了,请退出重试.')
  }
})

function send() {
  if (!msg.value.trim()) return
  const content = msg.value.trim()
  ws.send(JSON.stringify({ type: 'user', content }))
  msg.value = ''
}
</script>

<style scoped>
.container {
  width: 800px;
  margin: 50px auto;
  background: #fff;
  border-radius: 20px;
  padding: 20px;
  box-shadow: 0 15px 30px rgba(0, 0, 0, 0.05);
  text-align: center;
}
.chat-wrapper {
  display: flex;
  border: 1px solid #ccc;
  height: 300px;
  margin-bottom: 15px;
  border-radius: 12px;
  overflow: hidden;
}
textarea {
  width: 90%;
  padding: 10px;
  border-radius: 10px;
  border: 1px solid #ccc;
  resize: none;
}
button {
  margin-top: 10px;
  padding: 10px 20px;
  background: #007aff;
  color: white;
  border: none;
  border-radius: 10px;
  cursor: pointer;
}
button:hover {
  background: #005fdb;
}
</style>
