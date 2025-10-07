#!/bin/bash

set -e  # Выход при любой ошибке

# Настройки
KAFKA_BROKERS="localhost:9091,localhost:9092,localhost:9093"
INTERNAL_KAFKA_BROKERS="kafka1:29091,kafka2:29092,kafka3:29093"
REPLICATION_FACTOR=3
PARTITIONS=6

# Определяем контекст запуска
if [ "$IN_DOCKER" = "true" ] || [ -f "/.dockerenv" ]; then
    echo "🔧 Running inside Docker container, using internal brokers..."
    KAFKA_BROKERS=$INTERNAL_KAFKA_BROKERS
else
    echo "🏠 Running on host, using localhost brokers..."
fi

# Функция для проверки доступности Kafka
wait_for_kafka() {
    echo "⏳ Waiting for Kafka to be ready..."

    local max_retries=30
    local retry_count=0

    until kafka-topics --bootstrap-server $KAFKA_BROKERS --list 2>/dev/null; do
        retry_count=$((retry_count + 1))
        if [ $retry_count -ge $max_retries ]; then
            echo "❌ Kafka is not ready after $max_retries attempts. Exiting."
            exit 1
        fi
        echo "Attempt $retry_count/$max_retries: Kafka not ready, retrying in 5 seconds..."
        sleep 5
    done

    echo "✅ Kafka is ready!"
}

# Список топиков для создания
TOPICS=(
    "crypto.ticker.raw:${PARTITIONS}"
    "crypto.errors:3"
)

echo "🚀 Creating Kafka topics on ${KAFKA_BROKERS}..."

# Ждем пока Kafka станет доступен
wait_for_kafka

# Создаем топики
for topic_config in "${TOPICS[@]}"; do
    IFS=':' read -r topic_name partitions <<< "$topic_config"

    echo "📝 Creating topic: ${topic_name} with ${partitions} partitions and replication factor ${REPLICATION_FACTOR}..."

    # Проверяем, существует ли топик
    if kafka-topics --bootstrap-server $KAFKA_BROKERS --list | grep -q "^${topic_name}$"; then
        echo "⚠️  Topic ${topic_name} already exists, skipping..."
        continue
    fi

    # Создаем топик
    kafka-topics --bootstrap-server $KAFKA_BROKERS \
        --create \
        --topic "$topic_name" \
        --partitions "$partitions" \
        --replication-factor $REPLICATION_FACTOR \
        --config compression.type=snappy \
        --config retention.ms=604800000 \
        --if-not-exists

    if [ $? -eq 0 ]; then
        echo "✅ Topic ${topic_name} created successfully"
    else
        echo "❌ Failed to create topic ${topic_name}"
        exit 1
    fi
done

echo ""
echo "🎉 Topic creation completed!"
echo ""

# Показываем информацию о созданных топиках
echo "📋 Topic details:"
for topic_config in "${TOPICS[@]}"; do
    IFS=':' read -r topic_name partitions <<< "$topic_config"
    echo ""
    echo "📊 Topic: ${topic_name}"
    kafka-topics --bootstrap-server $KAFKA_BROKERS --describe --topic "$topic_name"
done

echo ""
echo "🌐 Kafka UI is available at: http://localhost:9020"