# Operación

## Primer despliegue en Railway
Son cuatro servicios del mismo repositorio, en un solo proyecto. Se configuran en el panel: `railway.json` deja de leerse el 1 de enero de 2027.

| Servicio | Directorio raíz | Volumen | Dominio público |
|---|---|---|---|
| `postgres` | `/app/deploy/postgres` | `/var/lib/postgresql` | no |
| `migrate` | `/app` | no | no |
| `app` | `/app` | no | sí, puerto 8000 |
| `backup` | `/app/deploy/backup` | `/backups` | no |

1. Activar la verificación en dos pasos en Railway y en GitHub.
2. En una computadora de confianza, crear la llave de respaldos: `age-keygen -o fynance-backup.txt`. Guardar el archivo **fuera del servidor**, en dos lugares. Sin él no se puede restaurar nada.
3. Crear `postgres` con su volumen **antes del primer arranque**. El rol limitado de la app solo se crea con el volumen vacío.
4. Crear los demás servicios con estas variables, nunca en Git. Sellar las contraseñas y llaves después de guardarlas aparte, porque una variable sellada no se puede volver a ver.

| Servicio | Variable | Valor |
|---|---|---|
| `postgres` | `POSTGRES_USER`, `POSTGRES_DB` | `fynance` |
| `postgres` | `POSTGRES_PASSWORD`, `APP_DB_PASSWORD` | dos contraseñas largas distintas, solo letras y números |
| `app`, `migrate` | `APP_KEY` | salida de `go run . key:generate --show`. Guardar una copia junto a la llave de respaldos: sin ella dejan de servir los códigos de verificación |
| `app`, `migrate` | `APP_URL` | dirección pública con `https://` |
| `app`, `migrate` | `APP_NAME`, `APP_LOCALE`, `APP_FALLBACK_LOCALE` | `Fynance`, `es`, `en` |
| `app`, `migrate` | `SESSION_DRIVER`, `CACHE_STORE`, `QUEUE_CONNECTION` | `database`, `database`, `sync` |
| `app` | `SESSION_LIFETIME`, `SESSION_SECURE_COOKIE` | `120`, `true` |
| `app` | `PORT` | `8000` |
| `app` | `TRUSTED_PROXIES` | `*`: confía solo en el proxy que llama directo |
| `app` | `VISITOR_IP_HEADER` | `X-Real-IP`: Railway la sobrescribe siempre. En `X-Forwarded-For` pone al final su propio proxy, que cambia en cada conexión, y los límites de intentos no servirían |
| `app` | `DATABASE_URL` | `postgres://fynance_app:APP_DB_PASSWORD@postgres.railway.internal:5432/fynance?sslmode=disable` |
| `migrate` | `DATABASE_URL` | la misma, con `fynance` y `POSTGRES_PASSWORD` |
| `app`, `migrate` | `MAIL_MAILER`, `MAIL_FROM_ADDRESS`, `MAIL_FROM_NAME`, `RESEND_API_KEY` | proveedor de correo. Con `log` no llegan los correos |
| `app` | `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY` | salida de `go run . push:keys`. Sin ellas no hay avisos; si se cambian, cada quien debe volver a activarlos |
| `backup` | `PGHOST`, `PGUSER`, `PGDATABASE`, `PGPASSWORD` | `postgres.railway.internal`, `fynance`, `fynance` y `POSTGRES_PASSWORD` |
| `backup` | `BACKUP_RECIPIENT` | llave pública `age1...` del paso 2 |
| `backup` | `BACKUP_REMOTE` | `offsite:NOMBRE_DEL_BUCKET`, en un almacenamiento compatible con S3 **fuera de Railway** |
| `backup` | `RCLONE_CONFIG_OFFSITE_TYPE`, `RCLONE_S3_NO_CHECK_BUCKET` | `s3`, `true` |
| `backup` | `RCLONE_CONFIG_OFFSITE_PROVIDER`, `..._ENDPOINT`, `..._REGION`, `..._ACCESS_KEY_ID`, `..._SECRET_ACCESS_KEY` | datos de ese almacenamiento, con el mismo prefijo |

La contraseña del dueño **no** va en `app`: con ella, quien tome control de la app podría borrar el diario. `sslmode=disable` es correcto porque la red privada de Railway ya va cifrada con WireGuard. No activar el acceso público de `postgres`.

5. Ajustes de cada servicio:
   - `migrate`: comando de inicio `/srv/fynance migrate --force`, reinicio `Never`.
   - `app`: revisión de salud en `/ready`, dominio al puerto 8000.
   - `backup`: volumen en `/backups`, comando de inicio `/usr/local/bin/backup.sh`, horario `0 9 * * *` (UTC), reinicio `Never`. Así solo gasta mientras respalda.
6. Crear a la primera persona: en `migrate`, agregar `NEW_USER_NAME` y `NEW_USER_EMAIL`, cambiar por una vez el comando a `/srv/fynance user:create` y desplegar. Después **regresar el comando y quitar esas dos variables**. La persona elige su contraseña en «Olvidé mi contraseña», así que el correo ya debe funcionar. Las demás entran por invitación.
7. Comprobar tras el primer despliegue, porque la documentación de Railway no lo aclara:
   - Que la cookie de sesión salga como `Secure` y los enlaces del correo empiecen con `https://`.
   - Que el sexto intento de entrar con el mismo correo se bloquee aunque cambie la conexión, desde una red con una sola salida a internet.

Cada push despliega `migrate` y `app`. `/ready` responde 503 hasta que corren todas las migraciones, y mientras tanto sigue en línea la versión anterior. Si una migración falla, la versión nueva no entra.

`compose.yaml` arma lo mismo en una computadora, para ensayar.

## Alguien perdió su teléfono
Con un código de respaldo puede entrar y, desde su perfil, desactivar la verificación y volver a activarla con otro teléfono. Si tampoco tiene códigos, **confirmar en persona o por llamada que es quien dice ser** y, en `migrate`, cambiar por una vez el comando a `/srv/fynance user:remove-two-factor SU_CORREO`, desplegar y regresar el comando. Queda registrado en `audit_events`.

Si se restaura un respaldo con otra `APP_KEY`, quien tenga la verificación activa necesitará lo mismo.

## Respaldos
Railway enciende `backup` una vez al día, a las 09:00 UTC, y se apaga al terminar. En el volumen se conservan 30 días; en el almacenamiento externo no se borra nada. Manual: ejecutar el horario de `backup` desde Railway. Revisar cada semana que el registro diga `backup ok`.

La copia externa se probó con Cloudflare R2 el 30 de diciembre de 2026. Si se cambia de proveedor o de claves, correr un respaldo manual y confirmar que el archivo llegó. Sin destino externo, perder el proyecto de Railway es perder también los respaldos. Las copias de volumen de Railway ayudan ante un error, pero se borran junto con el volumen y no van cifradas con nuestra llave.

## Restaurar
Siempre se restaura a una base nueva; la actual no se toca. Los comandos son para el ensayo con `compose.yaml` en una computadora de confianza, con un respaldo descargado del almacenamiento externo: así la llave privada nunca llega al servidor.

```sh
docker compose exec backup verify.sh
docker compose cp fynance-backup.txt backup:/tmp/identity.txt
docker compose exec backup restore.sh /backups/ARCHIVO.dump.age /tmp/identity.txt fynance_restored
docker compose exec backup rm /tmp/identity.txt
```

`restore.sh` falla si algún movimiento no cuadra o si faltan los candados del diario. Comparar la línea `balances` con la de `verify.sh` del momento del respaldo. En una emergencia real, quitar a `backup` el horario y el comando de inicio para que se quede encendido, correr los mismos programas en su consola (`railway ssh`), cambiar el nombre de la base en `DATABASE_URL` de `app` y `migrate`, y en `PGDATABASE` de `backup`, y volver a desplegar. Al terminar, regresar el horario y el comando. Si la llave privada tocó el servidor, crear otra. Ensayarlo antes de invitar a la familia y luego cada mes.

## Volver a una versión anterior
Desplegar el commit anterior. Las migraciones solo agregan, así que la versión previa sigue funcionando. Si hubo daño en los datos, restaurar un respaldo.

## Bitácora
`audit_events` guarda quién cambió accesos, acuerdos, cuentas, presupuestos y pagos programados, y quién descargó movimientos. No contiene montos ni correos y no se puede editar.
