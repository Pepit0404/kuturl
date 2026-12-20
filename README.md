# kuturl

Minimalist url shortener

## Deploy

### Create a docker compose file**

```bash
mkdir kuturl
cd kuturl
vi docker-compose.yml
```

Past this:

```bash
curl https://raw.githubusercontent.com/Pepit0404/kuturl/main/docker-compose.yml -O docker-compose.yml
```

### Customize environment variables

```bash
# Download .env.example
curl https://raw.githubusercontent.com/Pepit0404/kuturl/main/.env.example -O .env.example

# Configure environment
cp .env.example .env
```

### Start the application

```bash
docker compose up -d
```

#### Start from source

Clone the project and run with

```bash
docker compose -f docker-compose.dev.yml up -d --build
```

## Access points

- 🌐 **Frontend**: <http://localhost:4480>
- 🔌 **Backend API**: <http://localhost:4481>
- 🗄️ **DataBase**: `localhost:3366` _user:kuturl , password:shorterurl_
