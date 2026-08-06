一把小工具的集合，一个二进制带好几个子命令，都从标准输入输出走，方便接管道。

子命令：
  upper / lower   转大小写
  trim            去首尾空白
  title           首字母大写
  reverse         把整段文字倒过来
  wc              数单词
  lines           数非空行
  sort            行排序
  dedup           去掉重复行
  nospace         去掉所有空白粘一起

用法：
  echo hello | go-cli-toolkit upper
  cat 名单.txt | go-cli-toolkit sort