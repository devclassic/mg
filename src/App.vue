<template>
  <h1>Hello World</h1>
  <div>事件值 {{ state.i }}</div>
  <div>
    <input v-model="state.name" type="text" />
    <button @click="hello()">提交</button>
  </div>
</template>

<script setup>
  import { reactive } from 'vue'
  import { Native, events } from './bindings'

  const state = reactive({
    name: '',
    i: 0,
  })

  events.fuck.on(i => {
    state.i = i
  })

  const hello = async () => {
    alert(await Native.hello(state.name))
  }
</script>
