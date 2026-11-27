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
          <div :class="{ 'workspace-surface': route.path !== '/' }">
            <component :is="Component" />
          </div>
        </section>
      </transition>
    </router-view>
  </v-main>
</template>
