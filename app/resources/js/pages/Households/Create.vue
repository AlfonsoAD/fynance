<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';

const form = useForm({ name: '' });
</script>

<template>
    <AppLayout title="Crea el espacio de tu familia" :workspace="null">
        <form class="grid max-w-[560px] gap-6 pt-6" @submit.prevent="form.post('/household')">
            <p>Aquí llevan juntos el dinero del hogar. Lo de tu espacio personal no se comparte.</p>
            <TextField
                v-model="form.name"
                label="¿Cómo se llama?"
                maxlength="60"
                required
                placeholder="Casa"
                :error="form.errors.name"
            />
            <button class="btn-primary" :disabled="form.processing">
                {{ form.processing ? 'Creando…' : 'Crear espacio familiar' }}
            </button>
        </form>
    </AppLayout>
</template>
