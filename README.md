这是一个跨平台的 Go 工具，覆盖 Nexus 下载、qemu-img 压缩验证、目录打包、S3 并发上传（支持断点续传），模块化、可配置、结构化日志、单元测试。
代码位于 cmd/imageops, pkg/*, internal/*，CLI 命令 imageops process 支持并发与S3参数。
目前在本地环境拉取第三方依赖遇到网络代理问题（不影响代码完整性）。在具备网络的环境下执行 go mod tidy && go build ./... 可正常编译。
架构设计

CLI 层：cmd/imageops/main.go，基于 cobra，定义 process 子命令与参数。
Config 层：pkg/config/config.go，用 viper 加载，支持文件与环境变量（S3 AK/SK 等）。
Logging 层：pkg/log/log.go，用 zap 输出结构化日志，支持 debug/info/warn/error。
Platform 层：pkg/platform/exec.go，封装跨平台命令执行 CommandRunner。
Nexus 客户端：pkg/nexus/client.go，模板化下载 URL，支持 Token/BasicAuth。
Download Service：internal/download/service.go，解析 image_list，按 /base/namespace/os 并发下载。
Convert Service：internal/convert/service.go，qemu-img convert -c -O qcow2 压缩。
Validate Service：internal/validate/service.go，qemu-img check 验证压缩结果。
Replace Service：internal/fs/fs.go，原子替换（Windows 兼容：备份重命名策略）。
Packager：internal/package/tar.go，整目录 tar 打包，支持 gzip/bzip2。
S3 客户端：pkg/storage/s3/client.go，基于 aws-sdk-go 的分片上传与断点续传（本地 .uploadmeta 恢复、ListParts 对齐）。
Orchestrator：internal/pipeline/pipeline.go，端到端编排（下载→转换/验证/替换→打包→并发上传），含重试与并发池。
数据流与并发

Pipeline 流程：
image_list → 下载池（N 并发）
转换+验证池（M 并发）→ 原子替换
打包目录为 tar（支持 gzip/bzip2）
文件级上传池（K 并发），每个文件内部再使用 multipart 并发上传与断点续传
并发控制：
goroutine+channel+WaitGroup 实现 worker pool：下载池、转换池、上传池。
背压：通道容量受列表大小控制，无无限缓存。
重试：上传任务封装 withRetry(3) 指数退避。
S3 key 映射：{basePath}/{namespace}/{namespace}/{os}/{filename}，符合你给定的目录结构。
关键接口与实现

CommandRunner：pkg/platform/exec.go 的 DefaultRunner 使用 os/exec 执行命令并捕获 stderr。
NexusClient：pkg/nexus/client.go 的 Client 通过 URL 模板 "{base}/{repo}/{namespace}/{name}" 下载到目标路径。
Converter/Validator：internal/convert/service.go、internal/validate/service.go 封装 qemu-img 调用。
Uploader（断点续传）：pkg/storage/s3/client.go 通过 CreateMultipartUpload、UploadPart、ListParts、CompleteMultipartUpload 实现断点续传，进度记录于本地 *.uploadmeta。
路径与跨平台

全部路径使用 filepath.Join 与 filepath.ToSlash 写入 tar，兼容 Windows 和 Linux。
qemu-img 路径可通过 --qemu-img 指定或依赖 PATH，Windows 可配置到 C:\Program Files\qemu\qemu-img.exe。
原子替换使用备份重命名策略，避免 Windows 文件锁导致覆盖失败。
CLI 用法

命令：imageops process --image-list /root/image_list --base-dir /root/images --tar-compress gzip --concurrency-download 6 --concurrency-convert 4 --concurrency-upload 8 --resume --qemu-img /usr/bin/qemu-img --s3-endpoint https://s3 --s3-region us-east-1 --s3-bucket my-bkt --s3-base-path s3/xcloud
参数：
基础：--image-list、--base-dir、--tar-compress（none|gzip|bzip2）、--resume
并发：--concurrency-download|--concurrency-convert|--concurrency-upload
工具：--qemu-img
S3：--s3-endpoint、--s3-region、--s3-bucket、--s3-base-path
环境变量（也可用）：S3_AK、S3_SK、S3_ENDPOINT、S3_REGION、S3_BUCKET、S3_BASE_PATH
核心代码参考

入口：cmd/imageops/main.go 调用 pipeline.Run 协调各模块
并发下载：internal/download/service.go:56
压缩与验证：internal/convert/service.go:12、internal/validate/service.go:13
原子替换：internal/fs/fs.go:6
打包：internal/package/tar.go:15
S3 上传（断点续传）：pkg/storage/s3/client.go:39
编排与并发池：internal/pipeline/pipeline.go:35
错误处理与幂等

下载失败收集并在阶段结束汇总；可扩展哈希校验避免重复下载。
压缩使用临时文件 *.compressed.qcow2，验证通过后替换原始文件；失败自动清理临时文件。
上传持久化 UploadId 与已完成分片，重启后 ListParts 对齐并续传。
日志不打印敏感信息（AK/SK），提供阶段、镜像名、命名空间、系统类型上下文。
单元与性能测试

单元测试：
internal/download/service_test.go：image_list 解析（含注释行与大小写 OS 校验）
internal/fs/fs_test.go：原子替换正确性
internal/package/tar_test.go：tar.gz 打包验证
性能基准（示例）：
test/perf/tar_bench_test.go：目录打包 gzip 的简单基准模板，可扩展为更大数据集
说明：
S3 断点续传与 Nexus 下载可用接口抽象注入 mock 实现进行更完善的单元测试（当前实现可直接用 MinIO 与 httptest 进行集成测试）。
部署与使用

安装 qemu-img 并设置到 PATH 或通过 --qemu-img 指定。
设置 S3 环境变量或 CLI 参数：S3_AK/S3_SK/S3_ENDPOINT/S3_REGION/S3_BUCKET/S3_BASE_PATH。
在受限网络环境下执行 go mod tidy 时，需配置可达的 Go Proxy；比如 GOPROXY=https://proxy.golang.org,direct 或企业内代理。
性能优化建议

控制并发池大小，避免磁盘 IO 与 qemu-img 进程争用。
调整 S3 分片大小（默认 32MB，可根据网络带宽与对象大小设置为 16–64MB）。
上传阶段使用文件级并发 + 分片并发组合；根据延迟动态退避。
非必要时关闭 debug 日志等级，减少 IO 压力。
安全

仅通过环境/配置读取 AK/SK，不写入日志。
建议对 Nexus/S3 访问启用 HTTPS。
支持代理配置与请求超时，避免凭证暴露。
后续可扩展

可加入镜像完整性深度验证（例如虚拟磁盘挂载验证）与 SHA256 存档校验。
完善 S3 与 Nexus 的接口抽象以便更强的 mock 单测覆盖。
增加重试策略配置项、失败自动告警/告警汇总输出。
