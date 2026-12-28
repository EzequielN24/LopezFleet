# Imagen de desarrollo local para el frontend (React + Vite)
FROM node:24-alpine

WORKDIR /app

# Instalar dependencias primero para aprovechar la caché de capas
COPY package.json package-lock.json ./
RUN npm ci

# Copiar el resto del código fuente
COPY . .

EXPOSE 5173

# Exponer Vite en todas las interfaces para acceder desde el navegador del host
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]
