# MikroTik Monitor API Documentation

Base URL: `http://localhost:8080/api`

## Authentication

All endpoints (except `/health` and `/auth/login`) require a JWT token in the Authorization header.

```
Authorization: Bearer <token>
```

---

## 🔓 Public Endpoints

### Health Check
```
GET /health
```
Returns server health status and connection pool statistics.

**Response:**
```json
{
  "status": "ok",
  "pool": {
    "active_connections": 2,
    "connections": [...]
  },
  "ws_clients": 1
}
```

---

### Login
```
POST /auth/login
```
Authenticate and receive JWT token.

**Request Body:**
```json
{
  "username": "admin",
  "password": "admin123"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": "uuid",
    "username": "admin",
    "role": "admin"
  },
  "expires_in": 86400
}
```

---

## 🔐 Protected Endpoints (Require JWT)

### Current User
```
GET /auth/me
```
Returns current authenticated user.

### Change Password
```
POST /auth/change-password
```
**Request Body:**
```json
{
  "current_password": "old_password",
  "new_password": "new_password_min_8_chars"
}
```

---

## 👤 Admin Only Endpoints

### Register New User
```
POST /auth/register
```
**Request Body:**
```json
{
  "username": "newuser",
  "password": "password123",
  "role": "user"
}
```
Roles: `admin`, `user`, `readonly`

### List Users
```
GET /users
```

### Update User
```
PUT /users/:id
```
**Request Body:**
```json
{
  "role": "admin",
  "enabled": true
}
```

### Delete User
```
DELETE /users/:id
```

---

## 📡 Router Management

### List All Routers
```
GET /routers
```
**Query Parameters:**
- `enabled_only=true` - Only return enabled routers

### Get Router by Host
```
GET /routers/:host
```

### Add Router
```
POST /routers
```
**Request Body:**
```json
{
  "host": "192.168.1.1",
  "name": "Main Router",
  "username": "admin",
  "password": "routerpassword",
  "wan_interface": "ether1",
  "monitored_interfaces": ["ether1", "ether2", "wlan1"],
  "check_interval": 30
}
```

### Update Router
```
PUT /routers/:host
```
**Request Body:** (all fields optional)
```json
{
  "name": "Updated Name",
  "password": "new_password",
  "wan_interface": "pppoe-out1",
  "monitored_interfaces": ["ether1"],
  "enabled": false
}
```

### Delete Router
```
DELETE /routers/:host
```

### Get Router Alert Config
```
GET /routers/:host/config
```

### Update Router Alert Config
```
PUT /routers/:host/config
```
**Request Body:**
```json
{
  "cpu_warning_threshold": 80,
  "cpu_critical_threshold": 95,
  "memory_warning_threshold": 85,
  "memory_critical_threshold": 95,
  "alerts_enabled": true
}
```

---

## 🚨 Alerts

### List Alerts
```
GET /alerts
```
**Query Parameters:**
- `router_host` - Filter by router
- `alert_type` - Filter by type (high_cpu, high_memory, interface_down, etc.)
- `severity` - Filter by severity (info, warning, critical)
- `active_only` - Only active alerts (default: true)
- `resolved_only` - Only resolved alerts
- `acknowledged` - Only acknowledged alerts
- `limit` - Max results (default: 100)
- `offset` - Pagination offset

### Get Alert by ID
```
GET /alerts/:id
```

### Get Alert Statistics
```
GET /alerts/stats
```
**Response:**
```json
{
  "data": {
    "total_active": 5,
    "total_resolved": 20,
    "by_severity": {"critical": 2, "warning": 3},
    "by_type": {"high_cpu": 1, "interface_down": 2},
    "by_router": {"192.168.1.1": 3},
    "acknowledged": 1,
    "unacknowledged": 4
  }
}
```

### Get Alert History
```
GET /alerts/history
```
Returns resolved alerts.

### Acknowledge Alert
```
POST /alerts/:id/ack
```
**Request Body:**
```json
{
  "acked_by": "admin"
}
```

### Resolve Alert
```
POST /alerts/:id/resolve
```

### Delete Alert
```
DELETE /alerts/:id
```

### Acknowledge All Alerts
```
POST /alerts/ack-all
```
**Request Body:**
```json
{
  "acked_by": "admin",
  "router_host": "192.168.1.1"
}
```

---

## 📊 Direct Router Queries

These endpoints query the MikroTik router directly (not from database).

### Get Router Info
```
POST /router/info
```
**Request Body:**
```json
{
  "host": "192.168.1.1",
  "username": "admin",
  "password": "password"
}
```

### Get Interfaces
```
POST /router/interfaces
```

### Get Traffic
```
POST /router/traffic
```
**Request Body:**
```json
{
  "host": "192.168.1.1",
  "username": "admin",
  "password": "password",
  "interface": "ether1"
}
```

### Get Netwatch Status
```
POST /router/netwatch
```

### Get CPU/Memory Usage
```
POST /router/resources
```
**Response:**
```json
{
  "data": {
    "cpu_usage": 15.5,
    "free_memory_mb": 128.5,
    "memory_total_mb": 256.0,
    "memory_used_mb": 127.5,
    "memory_usage_percent": 49.8,
    "uptime": "5d3h25m",
    "architecture": "arm",
    "version": "7.14",
    "board_name": "RB750Gr3"
  }
}
```

### Get System Logs
```
POST /router/logs
```
**Request Body:**
```json
{
  "host": "192.168.1.1",
  "username": "admin",
  "password": "password",
  "topics": "error",
  "limit": 50
}
```

### Get Log Statistics
```
POST /router/logs/stats
```

### Get DHCP Leases
```
POST /router/dhcp/leases
```

### Get Active DHCP Leases
```
POST /router/dhcp/leases/active
```

### Get DHCP Lease Statistics
```
POST /router/dhcp/leases/stats
```

### Get DHCP Servers
```
POST /router/dhcp/servers
```

---

## 🔌 WebSocket Endpoints

WebSocket endpoints for real-time data streaming.

### Real-time Traffic
```
WS /ws/traffic
```
**Headers:**
```
X-Mikrotik-Host: 192.168.1.1
X-Mikrotik-Username: admin
X-Mikrotik-Password: password
X-Mikrotik-Interface: ether1
```

### Real-time CPU/Memory
```
WS /ws/cpu_memoryusage
```
**Headers:**
```
X-Mikrotik-Host: 192.168.1.1
X-Mikrotik-Username: admin
X-Mikrotik-Password: password
```

### Real-time Alerts
```
WS /ws/alerts
```
**Query Parameters:**
- `router_host` - Filter alerts by router

**Messages received:**
```json
{"type": "initial", "alerts": [...], "count": 5}
{"type": "stats", "stats": {...}}
{"type": "new_alert", "alert": {...}}
```

---

## 🔴 Error Responses

All endpoints return errors in this format:
```json
{
  "error": "Error message here"
}
```

**HTTP Status Codes:**
- `400` - Bad Request (invalid input)
- `401` - Unauthorized (missing/invalid token)
- `403` - Forbidden (insufficient permissions)
- `404` - Not Found
- `409` - Conflict (e.g., duplicate entry)
- `429` - Too Many Requests (rate limited)
- `500` - Internal Server Error

---

## 📋 Alert Types

| Type | Description |
|------|-------------|
| `high_cpu` | CPU usage exceeds threshold |
| `high_memory` | Memory usage exceeds threshold |
| `interface_down` | Monitored interface is down |
| `netwatch_down` | Netwatch target unreachable |
| `isp_down` | ISP connection down |
| `router_offline` | Cannot connect to router |
| `link_down` | Link-downs detected |
| `high_error` | High TX/RX error rate |

---

## 🔐 Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | 8080 | Server port |
| `JWT_SECRET` | (generated) | JWT signing key |
| `ENCRYPTION_KEY` | (generated) | Router password encryption |
| `MIKROTIK_API_PORT` | 8728 | MikroTik API port |
| `RATE_LIMIT` | 100 | Requests per minute |
| `DB_PATH` | ./data/mikrotik_monitor.db | SQLite database path |
