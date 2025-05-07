<template>
  <div class="message-list">
    <p v-for="(msg, index) in messages" :key="index">{{ msg }}</p>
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
  background: #fff;
  overflow-y: scroll;
}
.message-list p {
  text-align: left;
  margin: 6px 0;
  color: #333;
}
</style>
