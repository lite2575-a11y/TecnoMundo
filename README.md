# TecnoMundo - Gestión de Inventario

## 📱 Descripción

Aplicación móvil para gestión de inventario de productos electrónicos y tecnológicos. Permite administrar productos (nombre, precio, cantidad, disponibilidad) con autenticación de usuarios.

Desarrollada como proyecto universitario, migrada desde una versión original en Go a Kotlin/Android.

## 🛠️ Tecnologías

- **Lenguaje:** Kotlin
- **UI:** Jetpack Compose (Material 3)
- **Base de datos:** Room (SQLite)
- **Autenticación:** BCrypt para hash de contraseñas
- **Arquitectura:** MVVM + Repository Pattern
- **Mínimo SDK:** Android 7.0 (API 26)

## 📥 Instalación

1. Descarga el archivo `tecnomundo.apk`
2. Transfiere el archivo a tu dispositivo Android
3. Habilita "Orígenes desconocidos" en Ajustes → Seguridad (si es necesario)
4. Toca el archivo APK e instala
5. Abre la aplicación "TecnoMundo"

## 🔐 Autenticación

- **Registro:** Crea una cuenta con usuario y contraseña
- **Login:** Inicia sesión con tus credenciales
- Las contraseñas se almacenan de forma segura con BCrypt

## 📋 Funcionalidades

- ✅ Registro de nuevos usuarios
- ✅ Inicio de sesión
- ✅ Ver listado de productos
- ✅ Agregar nuevo producto (nombre, precio, cantidad, disponibilidad)
- ✅ Editar producto existente
- ✅ Eliminar producto
- ✅ Buscar productos por nombre
- ✅ Persistencia local (funciona sin internet)


