<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3';
import { ref } from 'vue';
import { turnNote } from '@/lib/chores';
import type { ChoreTurn } from '@/types';

const props = defineProps<{
    turn: ChoreTurn;
    base: string;
    me: string;
    today: string;
    canFinish?: boolean;
    fromHome?: boolean;
}>();

const busy = ref(false);

function finish() {
    router.put(
        `${props.base}/turns/${props.turn.id}`,
        { status: 'done', from: props.fromHome ? 'home' : '' },
        { preserveScroll: true, onStart: () => (busy.value = true), onFinish: () => (busy.value = false) },
    );
}
</script>

<template>
    <li class="row">
        <Link :href="`${base}/turns/${turn.id}`" class="group min-w-0 flex-1 wrap-anywhere">
            <span class="block font-semibold group-hover:underline">{{ turn.name }}</span>
            <span class="text-[15px]" :class="turn.due_on < today ? 'font-semibold text-out' : 'text-muted'">{{
                turnNote(turn, today, me)
            }}</span>
        </Link>
        <button
            v-if="canFinish"
            type="button"
            class="min-h-11 shrink-0 rounded-md border-2 border-ink px-4 font-extrabold hover:bg-wash disabled:opacity-60"
            :disabled="busy"
            :aria-label="`Ya hice ${turn.name}`"
            @click="finish"
        >
            Ya la hice
        </button>
    </li>
</template>
