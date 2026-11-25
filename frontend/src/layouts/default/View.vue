<template>
  <v-main>
    <router-view v-slot="{ Component, route }">
      <transition
        name="page"
        mode="out-in"
      >
        <section
          :key="route.path"
          class="page-content"
        >
          <component :is="Component" />
        </section>
      </transition>
    </router-view>
  </v-main>
</template>
