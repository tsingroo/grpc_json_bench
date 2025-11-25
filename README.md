## gRpc和Json的一些对比



#### 说明
- 腾讯云同机房测试
- go和Rust的简单样例测试
- http使用wrk测试
- gRpc使用ghz测试
- 都不向标准输出和标准错误输出打印日志
- 可能是ghz的性能不太好，同机房ghz使用16核的时候才能将2核的grpc服务端的Cpu压到满载

#### 基于proto文件生成go文件
- 1. 安装`protoc`、`protoc-gen-go`、`proto-gen-go-grpc`
- 2. cd到`protos`目录，创建`grpcv1`目录
- 3. 执行`protoc --go-grpc_out=./grpcv1/ --go-grpc_opt=paths=source_relative --go_out=./grpcv1/ --go_opt=paths=source_relative ./*.proto`


#### ghz命令
- `ghz --proto=./protos/service.proto --call=grpcv1.BenchService.Ping -d '{}'  -c 100  --duration=60s --insecure ${intra_dc_ip}$:8080`