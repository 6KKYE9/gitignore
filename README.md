# gitignore

每次开新仓库都要手敲 `.gitignore`，typo 还容易把 `*.exe` 写成 `*.exe ` 多一个空格导致失效。gitignore 内置几套常见语言规则，合并后直接打印或写进文件：

```bash
gitignore go node          # 打印合并规则
gitignore -w go node       # 追加写入 ./gitignore（去重，不覆盖已有）
gitignore -l               # 看支持哪些语言
```

支持：go / node / python / rust / c / java / general。写文件时如果某条规则已经存在就跳过，不会重复。

## License

MIT
