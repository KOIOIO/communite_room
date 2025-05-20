<template>
  <div class="message-list">
    <transition-group name="message-fade">
      <p v-for="(msg, index) in messages" :key="index">{{ msg }}</p>
    </transition-group>
  </div>
</template>

<script setup>
defineProps({
  messages: Array
})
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

.message-list p {
  text-align: left;
  margin: 6px 0;
  color: #333;
  padding: 8px 12px;
  border-radius: 6px;
  background: linear-gradient(135deg, #ffffff 0%, #f0f0f0 100%);
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
  max-width: 80%;
  word-wrap: break-word;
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