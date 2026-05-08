# go-kafka
# kafka operations

一、目录结构（推荐）
不要放：
- 中文目录
- Program Files
- 带空格路径
推荐：
D:\kafka\
 ├─ kafka_2.13-4.2.0\
 └─ kafka-logs\

--------------------------------------------------------------------------------
二、确认 Java 17
执行：
java -version

必须类似：
17.x.x

不要：
1.8

--------------------------------------------------------------------------------
三、修改 server.properties
打开：
config\server.properties

重点确认：
--------------------------------------------------------------------------------
1. log.dirs
改成：
log.dirs=D:/kafka/kafka-logs

注意：
用 /
--------------------------------------------------------------------------------
2. listeners
确认：
listeners=PLAINTEXT://localhost:9092
--------------------------------------------------------------------------------
3. node.id
确认：
node.id=1
--------------------------------------------------------------------------------
4. process.roles
确认：
process.roles=broker,controller
--------------------------------------------------------------------------------
5. controller.quorum.voters
确认：
controller.quorum.voters=1@localhost:9093
--------------------------------------------------------------------------------
四、进入 Kafka 根目录
cd D:\kafka\kafka_2.13-4.2.0
--------------------------------------------------------------------------------
五、生成 UUID
执行：
bin\windows\kafka-storage.bat random-uuid
输出类似：
abc123-xxxx-xxxx
复制。
--------------------------------------------------------------------------------
六、初始化 Kafka Storage（最关键）
执行：
bin\windows\kafka-storage.bat format --standalone -t abc123-xxxx-xxxx -c config\server.properties
成功会看到：
Formatting metadata directory
--------------------------------------------------------------------------------
七、启动 Kafka
执行：
bin\windows\kafka-server-start.bat config\server.properties
成功后：
你会看到大量日志。
最终类似：
[KafkaServer id=1] started

说明：
Kafka 已运行
