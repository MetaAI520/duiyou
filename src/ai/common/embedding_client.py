"""Embedding客户端抽象 — 队友（duiyou）AI中台。

设计原则：
- P8 研发/运行时模型分离
- A11 模型中立
- 硬规则#28：OTel GenAI接入
- 国产大模型：使用智谱GLM/Doubao/百度千帆的embedding API
"""

from abc import ABC, abstractmethod
from dataclasses import dataclass


@dataclass
class EmbeddingResponse:
    """Embedding响应。"""
    vector: list[float]
    dimension: int
    model: str
    tokens: int


class EmbeddingClient(ABC):
    """Embedding客户端抽象接口。"""

    @abstractmethod
    def embed(self, text: str, scene: str = "persona") -> EmbeddingResponse:
        """生成文本的向量表示。"""
        ...


class MockEmbeddingClient(EmbeddingClient):
    """测试用Mock客户端。生成确定性向量（基于文本hash）。"""

    def __init__(self, dimension: int = 128) -> None:
        self.dimension = dimension

    def embed(self, text: str, scene: str = "persona") -> EmbeddingResponse:
        # 基于文本内容生成确定性向量（测试可重复）
        seed = sum(ord(c) for c in text)
        vector = [((seed * (i + 1)) % 1000) / 1000.0 for i in range(self.dimension)]
        # 归一化
        magnitude = sum(v * v for v in vector) ** 0.5
        if magnitude > 0:
            vector = [v / magnitude for v in vector]
        return EmbeddingResponse(
            vector=vector,
            dimension=self.dimension,
            model="mock-embedding",
            tokens=len(text) // 2,
        )
