CREATE TABLE `app_config` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `key` varchar(50) NOT NULL DEFAULT '' COMMENT '查询唯一key',
  `summary` varchar(255) NOT NULL DEFAULT '' COMMENT '摘要描述',
  `namespace` varchar(50) NOT NULL DEFAULT '' COMMENT '命名空间',
  `struct` mediumtext NOT NULL COMMENT '结构',
  `content` longtext COMMENT '内容',
  `content_preview` longtext COMMENT '预览内容',
  `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态:1=显示,2=删除',
  `ctime` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `utime` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_namespace_key` (`namespace`,`key`),
  FULLTEXT KEY `idx_key_summary` (`key`,`summary`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='APP配置表';