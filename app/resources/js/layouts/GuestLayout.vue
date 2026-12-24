<script setup lang="ts">
import { Head, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

defineProps<{ title: string }>();
const page = usePage();
const toast = computed(() => (typeof page.flash.toast === 'string' ? page.flash.toast : null));
</script>

<template>
    <Head :title="title" />
    <div class="bg-[#f7ca3e] pt-16 pb-7 md:pt-24">
        <div class="mx-auto max-w-[460px] px-5">
            <h1 class="text-[40px] leading-[1.05] font-extrabold tracking-tight">{{ title }}</h1>
        </div>
    </div>
    <main class="mx-auto max-w-[460px] px-5 py-7">
        <p v-if="toast" role="status" class="mb-5 font-semibold">{{ toast }}</p>
        <slot />
    </main>
</template>
