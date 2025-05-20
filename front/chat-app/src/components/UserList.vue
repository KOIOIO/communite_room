<template>
  <div class="user-panel">
    <p class="online-count">当前在线: {{ users.length }}</p>
    <transition-group name="user-fade">
      <div class="user-item" v-for="(user, index) in users" :key="index">
        <p>{{ user }}</p>
      </div>
    </transition-group>
  </div>
</template>

<script setup>
defineProps({
  users: Array
})
</script>

<style scoped>
.user-panel {
  width: 200px;
  padding: 15px;
  background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
  border-radius: 10px;
  box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
  margin-right: 15px;
}

.online-count {
  font-size: 1.1rem;
  font-weight: bold;
  background: linear-gradient(45deg, #007aff, #005fdb);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  margin-bottom: 15px;
}

.user-item {
  padding: 8px 12px;
  margin: 5px 0;
  background: rgba(255, 255, 255, 0.8);
  border-radius: 6px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
  transition: transform 0.2s ease;
}

.user-item:hover {
  transform: translateX(5px);
}

.user-fade-enter-active {
  transition: all 0.3s ease;
}
.user-fade-leave-active {
  transition: all 0.3s ease;
}
.user-fade-enter-from,
.user-fade-leave-to {
  opacity: 0;
  transform: translateY(10px);
}
</style>