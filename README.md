## Job Center 作业中心

作业中心作为效能平台原子任务管理模块，提供原子任务的服务、执行和跟踪等功能。基于MicroService架构构建。

## MicroService

MicroService是基于公司的微服务框架Micro的示例项目。通过引入Micro的基础中间件、插件及公共工具集，简化了项目构建，开发人员只需关注业务逻辑开发即可。

## 代码结构

```js
MicroService
├── api                   // API逻辑层
│   ├── user.go           // 示例
│   └── group.go          // 示例
├── model                 // 数据库模型
│   ├── base.go           // 基础模型
│   ├── user.go           // 示例
│   └── group.go          // 示例
├── orm                   // 数据库ORM
│   └── database.go       // 封装gorm
├── router                // 路由
│   └── router.go         // 路由定义
├── util                  // 工具集
│   └── auth              // 密码加解密工具
├── v                     // 全局变量
│   ├── err_private.go    // 项目私有错误码
│   └── err_public.go     // 公共错误码
├── vendor                // 依赖包
├── version               // 版本
├── cfg.go                // 配置文件
├── server.go             // 服务入口
└── main.go               // 主函数
```
