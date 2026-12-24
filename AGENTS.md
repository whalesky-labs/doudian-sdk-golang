# 提交与发布

- 每次提交前阅读暂存区差异，将对调用方或维护者可感知的变化、兼容性和迁移步骤归纳到 `CHANGELOG.md` 的 `[Unreleased]`，与对应改动一起提交。分批提交时逐批整理。分类和示例见 [贡献指南](CONTRIBUTING.md#变更记录)。
- 有新版本时先同步标签并运行 `make changelog-sync`，检查归档结果。暂存后运行 `make changelog-check`，推送前核对本批各提交的变更说明。
- 发布前用 `make release-notes TAG=目标版本号` 预览正文。发布标签绑定通过验证的源码提交，发布后的历史归档由下一次同步完成。
