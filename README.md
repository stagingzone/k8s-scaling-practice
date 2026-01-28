# KEDA Auto-Scaling dengan RabbitMQ

Belajar Kubernetes auto-scaling menggunakan KEDA berdasarkan jumlah message di queue.

## Arsitektur

```
┌─────────────────────────────────────────────────────────────┐
│                     Kubernetes Cluster                       │
│                                                              │
│  ┌────────────┐     ┌─────────────┐     ┌────────────────┐  │
│  │  Publisher │────▶│  RabbitMQ   │◀────│  KEDA          │  │
│  │  (Python)  │     │  (Queue)    │     │  (Monitor)     │  │
│  └────────────┘     └──────┬──────┘     └───────┬────────┘  │
│                            │                     │           │
│                            ▼                     ▼           │
│                     ┌──────────────────────────────────┐    │
│                     │  Consumer Pods (1-3 replicas)    │    │
│                     │  Scaled by KEDA based on queue   │    │
│                     └──────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────┘
```

## Cara Kerja KEDA

- **Queue < 10 messages** → 1 consumer pod
- **Queue ≥ 10 messages** → scale up (max 3 pods)
- **Queue kosong 60 detik** → scale down ke 1 pod

## Struktur Project

```
├── app/
│   ├── consumer/           # Go consumer (proses message, delay 3 detik)
│   │   └── main.go
│   ├── publisher/          # Python publisher (kirim 15 msg tiap 15 detik)
│   │   ├── Dockerfile
│   │   ├── publisher.py
│   │   └── requirements.txt
│   ├── go.mod
│   └── go.sum
├── k8s/
│   ├── 01-rabbitmq.yaml    # RabbitMQ StatefulSet
│   ├── 02-consumer.yaml    # Consumer Deployment + KEDA ScaledObject
│   └── 03-publisher.yaml   # Publisher Deployment (replicas=0 by default)
├── scripts/
│   ├── deploy.sh           # Deploy semua ke Kubernetes
│   ├── watch.sh            # Monitor pods & queue
│   └── cleanup.sh          # Hapus semua resources
└── Dockerfile              # Consumer image
```

## Quick Start

### 1. Deploy

```bash
./scripts/deploy.sh
```

### 2. Mulai Monitoring

```bash
./scripts/watch.sh
```

### 3. Start Publisher (trigger scaling)

```bash
kubectl scale deployment publisher -n keda-learning --replicas=1
```

### 4. Stop Publisher

```bash
kubectl scale deployment publisher -n keda-learning --replicas=0
```

### 5. Cleanup

```bash
./scripts/cleanup.sh
```

## Requirements

- Docker Desktop dengan Kubernetes enabled
- Helm (untuk install KEDA)
- kubectl

## Yang Dipelajari

1. **KEDA** - Auto-scaling berdasarkan external metrics (RabbitMQ queue depth)
2. **RabbitMQ** - Message broker dengan queue durable
3. **Kubernetes Scaling** - Horizontal Pod Autoscaler managed by KEDA
4. **Message Processing** - QoS, acknowledgment, fair dispatch
