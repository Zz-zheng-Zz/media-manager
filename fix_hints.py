import os

app_path = 'App.go'

with open(app_path, 'r') as f:
    content = f.read()

content = content.replace('请输入上传指令 (日期+zzt)', '请输入上传指令')
content = content.replace('请输入下载指令 (日期+fy)', '请输入下载指令')
content = content.replace('请输入删除指令 (日期+zztfy)', '请输入删除指令')

with open(app_path, 'w') as f:
    f.write(content)

print("Updated App.go: Removed auth code hints")
