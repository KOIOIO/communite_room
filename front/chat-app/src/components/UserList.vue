<template>
  <div class="user-panel">
    <p>当前在线: {{ users.length }}</p>
    <div class="user-list">
      <p v-for="(user, index) in users" :key="index">{{ user }}</p>
    </div>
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
  padding: 10px;
  background: #fafafa;
  border-right: 1px solid #eee;
}
.user-list {
  max-height: 250px;
  overflow-y: auto;
}
</style>
