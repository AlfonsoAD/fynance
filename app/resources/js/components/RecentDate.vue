<script setup lang="ts">
import { computed, ref } from 'vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import TextField from '@/components/TextField.vue';
import { addDays } from '@/lib/dates';

const props = defineProps<{ today: string; min?: string; error?: string }>();
const model = defineModel<string>({ required: true });
const other = 'other';
const yesterday = addDays(props.today, -1);
const options = [
    { value: props.today, label: 'Hoy' },
    ...(!props.min || yesterday >= props.min ? [{ value: yesterday, label: 'Ayer' }] : []),
    { value: other, label: 'Otro día' },
];
const picked = ref(options.some((o) => o.value === model.value) ? model.value : other);
const choice = computed({
    get: () => picked.value,
    set: (value) => {
        picked.value = value;
        if (value !== other) model.value = value;
    },
});
</script>

<template>
    <div class="grid gap-4">
        <ChoiceGroup
            v-model="choice"
            inline
            label="¿Cuándo fue?"
            :options="options"
            :error="choice === other ? '' : error"
        />
        <TextField
            v-if="choice === other"
            v-model="model"
            label="Fecha"
            type="date"
            :min="min"
            :max="today"
            required
            :error="error"
        />
    </div>
</template>
