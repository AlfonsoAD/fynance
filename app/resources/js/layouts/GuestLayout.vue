<script setup lang="ts">
import { Head, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';
import FynanceLogo from '@/components/FynanceLogo.vue';
import { palette } from '@/lib/colors';

defineProps<{ title: string }>();
const page = usePage();
const toast = computed(() => (typeof page.flash.toast === 'string' ? page.flash.toast : null));
</script>

<template>
    <Head :title="title" />
    <div :style="{ '--space': palette.corn.value }" class="bg-hero pt-10 pb-7 md:pt-16">
        <div class="mx-auto max-w-[460px] px-5">
            <FynanceLogo class="mb-9 h-10 w-auto" />
            <h1 class="text-[40px] leading-[1.05] font-extrabold tracking-tight">{{ title }}</h1>
        </div>
    </div>
    <main class="mx-auto max-w-[460px] px-5 py-7">
        <p v-if="toast" role="status" class="mb-5 font-semibold">{{ toast }}</p>
        <slot />
    </main>
</template>
