<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{ today: string; spentDays: number[] }>();
const day = computed(() => Number(props.today.slice(8)));
const days = computed(() => new Date(Number(props.today.slice(0, 4)), Number(props.today.slice(5, 7)), 0).getDate());
const month = computed(() => new Date(`${props.today}T12:00:00`).toLocaleDateString('es-MX', { month: 'short' }));
const position = computed(() => ((day.value - 0.5) / days.value) * 100);
</script>

<template>
    <div class="mt-2 md:mt-4">
        <div
            role="img"
            :aria-label="`Días con gastos este mes: ${spentDays.length}`"
            class="flex h-[26px] items-end border-b-2 border-ink"
        >
            <span v-for="n in days" :key="n" class="flex flex-1 justify-center">
                <span :class="spentDays.includes(n) ? 'h-[18px] w-1 bg-ink' : 'h-1.5 w-px bg-ink/55'" />
            </span>
        </div>
        <div aria-hidden="true" class="relative mt-1.5 h-5 text-sm font-semibold">
            <span v-if="day > 4" class="absolute left-0">1 {{ month }}</span>
            <span class="absolute -translate-x-1/2" :style="{ left: `clamp(14px, ${position}%, calc(100% - 14px))` }"
                >hoy</span
            >
            <span v-if="day < days - 3" class="absolute right-0">{{ days }}</span>
        </div>
    </div>
</template>
