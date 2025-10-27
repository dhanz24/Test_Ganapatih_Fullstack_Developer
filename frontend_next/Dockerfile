FROM node:20-alpine

WORKDIR /app

RUN apk add --no-cache bash curl ca-certificates

RUN npm config set registry https://registry.npmmirror.com

COPY package*.json ./
RUN npm install --legacy-peer-deps

COPY . .

RUN cp .env.example .env.local

RUN npm run build

EXPOSE 3000
CMD ["npm", "start"]
