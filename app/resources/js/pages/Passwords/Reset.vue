<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import TextField from '@/components/TextField.vue';
import GuestLayout from '@/layouts/GuestLayout.vue';

const props = defineProps<{ token: string; email: string; valid: boolean }>();
const form = useForm({ token: props.token, email: props.email, password: '' });
</script>

<template>
    <GuestLayout :title="valid ? 'Crea una contraseña nueva' : 'Enlace vencido'">
        <template v-if="!valid">
            <p>Este enlace ya se usó o venció.</p>
            <Link href="/forgot-password" class="link mt-4">Pedir uno nuevo</Link>
        </template>
        <form v-else class="grid gap-5" @submit.prevent="form.post('/reset-password')">
            <TextField
                v-model="form.email"
                label="Correo"
                type="email"
                autocomplete="username"
                readonly
                :error="form.errors.email"
            />
            <TextField
                v-model="form.password"
                label="Contraseña nueva"
                type="password"
                autocomplete="new-password"
                minlength="10"
                required
                hint="Al menos 10 caracteres."
                :error="form.errors.password"
            />
            <button class="btn-primary" :disabled="form.processing">
                {{ form.processing ? 'Guardando…' : 'Guardar contraseña' }}
            </button>
        </form>
    </GuestLayout>
</template>
