"""AI可观测性模块 — REQ-0901/0902 + 硬规则#28。

子模块：
- otel：OTel GenAI span记录（OpenTelemetry GenAI semantic conventions）
- token_meter：Token监控（$4预警/$5熔断，EVAL-025）
- model_monitor：模型输出分布监控（KL散度+告警，P15模型静默更新检测）
"""
