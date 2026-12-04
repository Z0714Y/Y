module.exports = {
  // ===== 平台与仓库发现 =====
  platform: 'github', // 使用 GitHub 作为代码托管平台
  autodiscover: true, // 自动发现当前令牌有权访问的仓库
  autodiscoverFilter: ['Z0714Y/*'], // 仅扫描 Z0714Y 名下的仓库
  forkProcessing: 'disabled', // 跳过 Fork 仓库
  onboarding: false, // 不为缺少 Renovate 配置的仓库创建引导 PR
  requireConfig: 'optional', // 仓库没有独立 Renovate 配置文件时仍允许扫描
  extends: ['config:recommended'], // 使用 Renovate 官方推荐的基础规则
  ignorePaths: ['**/node_modules/**', '**/vendor/**'], // 忽略第三方依赖目录

  // ===== 更新与合并策略 =====
  automerge: true, // 启用符合条件的依赖更新自动合并
  automergeType: 'pr', // 通过 Pull Request 执行自动合并
  automergeStrategy: 'squash', // 合并时压缩为一个提交
  platformAutomerge: false, // 不使用 GitHub 平台侧的自动合并队列
  ignoreTests: true, // 不等待测试检查通过后才执行自动合并
  separateMajorMinor: false, // 不将主版本和次版本更新拆分为不同 PR
  recreateWhen: 'always', // 重新创建此前关闭或阻塞的更新 PR
  rangeStrategy: 'bump', // 更新依赖声明中的版本范围
  lockFileMaintenance: { enabled: true }, // 定期检查并更新锁定文件
  ignoreUnstable: true, // 忽略预发布版本更新

  // ===== PR 与分支数量限制 =====
  prHourlyLimit: 0, // 不限制每小时创建的 PR 数量
  prConcurrentLimit: 0, // 不限制同时开放的 PR 数量
  branchConcurrentLimit: 0, // 不限制同时存在的更新分支数量
};
