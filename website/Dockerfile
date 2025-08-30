# Multi-stage build for Vue 3 app
FROM node:20-alpine as build-stage

WORKDIR /app

# Copy package files
COPY package*.json ./

# Install dependencies
RUN npm ci --only=production

# Copy source code
COPY . .

# Build the Vue application
RUN npm run build

# Production stage
FROM nginx:mainline-alpine

VOLUME /tmp

LABEL maintainer="[bjoernbartels.earth] <coding@bjoernbartels.earth>"

ENV TZ=Europe/Berlin

RUN apk update && apk upgrade

# Copy nginx configuration
COPY nginx.conf /etc/nginx/nginx.conf

# Copy built Vue app from build stage
COPY --from=build-stage /app/dist /usr/share/nginx/html/

EXPOSE 80
