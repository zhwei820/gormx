# mysqlclient
## 背景

基于gorm2.0 封装的mysqlclient 支持以下功能

- 支持日志输出，以及trace id打印，支持慢日志打印，方便监控线上mysql错误行为。
- 统一了线上mysql配置，脱敏打印配置日志。
- 提供了常用的API，比如 AutoMigrateWithPanic 等 

