一把小工具的集合，一个二进制带好几个子命令，都从标准输入输出走，方便接管道。

子命令：
  upper / lower   转大小写
  trim            去首尾空白
  ltrim / rtrim  只去左 / 右侧空白
  title           首字母大写
  reverse         把整段文字倒过来
  wc              数单词
  lines           数非空行
  sort            行排序
  dedup           去掉重复行
  uniq            去掉相邻重复行
  nospace         去掉所有空白粘一起
  repeat          把整段重复 N 次（-n 指定次数，默认 2）
  slice           取第 m 到 n 个字符（-m 起始，-n 结束）
  base64          编解码（-d 解码）
  replace         正则替换（-p 正则 -r 替换串）
  count           统计每个字符出现次数
  head / tail     取前 / 后 N 行（-n 指定行数）
  freq            词频统计（按次数降序）

用法：
  echo hello | go-cli-toolkit upper
  cat 名单.txt | go-cli-toolkit sort
  echo abc | go-cli-toolkit repeat -n 3
  echo 你好世界 | go-cli-toolkit slice -m 1 -n 3