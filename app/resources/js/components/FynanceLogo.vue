<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';

// The second "n" stretches with the share of the budget already spent. Without a budget it keeps its resting width.
const props = defineProps<{ percent?: number | null }>();

const MIN = 40;
const MAX = 200;
const REST = 150;
const DURATION_MS = 700;

const target = computed(() =>
    props.percent == null ? REST : MIN + ((MAX - MIN) * Math.min(100, Math.max(0, props.percent))) / 100,
);
const width = ref(REST);
const secondN = computed(() => `M0 52V-6M0 20A20 20 0 0 1 20 0H${width.value - 20}A20 20 0 0 1 ${width.value} 20V52`);
let frame = 0;

function stretch() {
    cancelAnimationFrame(frame);
    const from = width.value;
    const to = target.value;
    if (from === to) return;
    if (matchMedia('(prefers-reduced-motion: reduce)').matches) {
        width.value = to;
        return;
    }
    const start = performance.now();
    const step = (now: number) => {
        const t = Math.min(1, Math.max(0, now - start) / DURATION_MS);
        width.value = from + (to - from) * (1 - (1 - t) ** 3);
        if (t < 1) frame = requestAnimationFrame(step);
    };
    frame = requestAnimationFrame(step);
}

onMounted(() => {
    stretch();
    watch(target, stretch);
});
onBeforeUnmount(() => cancelAnimationFrame(frame));
</script>

<template>
    <svg
        role="img"
        aria-label="fynance"
        fill="none"
        stroke="currentColor"
        stroke-width="12"
        :viewBox="`0 -32 ${354 + width} 104`"
    >
        <path d="M13 51V-12A14 14 0 0 1 27-26H34M0 0H32" />
        <path transform="translate(48 0)" d="M0-6V26A20 20 0 0 0 40 26M40-6V46A20 20 0 0 1 20 66H7" />
        <path transform="translate(110 0)" d="M0 52V-6M0 20A20 20 0 0 1 20 0H20A20 20 0 0 1 40 20V52" />
        <path transform="translate(171 0)" d="M40 20A20 20 0 0 0 0 20V26A20 20 0 0 0 40 26M40-6V52" />
        <path transform="translate(233 0)" :d="secondN" />
        <path :transform="`translate(${253 + width} 0)`" d="M38 11.3A20 20 0 0 0 0 20V26A20 20 0 0 0 38 34.7" />
        <path :transform="`translate(${308 + width} 0)`" d="M0 23H40V20A20 20 0 0 0 0 20V26A20 20 0 0 0 38 34.7" />
    </svg>
</template>
