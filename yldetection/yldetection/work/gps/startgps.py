import subprocess

from xmlrpc.server import SimpleXMLRPCServer
from socketserver import ThreadingMixIn
import serial
import time
import os
import Jetson.GPIO as GPIO
import socket

def isNetOK(testserver):
  s=socket.socket()
  s.settimeout(3)
  try:
    status = s.connect_ex(testserver)
    if status == 0:
      s.close()
      return True
    else:
      return False
  except Exception as e:
    return False

def isNetChainOK(testserver=('www.baidu.com',443)):
  isOK = isNetOK(testserver)
  return isOK

'''
可以修改下/etc/sudoers文件，给用户加上免密码sudo，类似：
username ALL=(ALL) NOPASSWD: ALL这样
'''

ct=0

def connet():
	os.system('sudo dhclient -v usb1')
	os.system('route add -net 0.0.0.0 usb1')
	time.sleep(3)
	chinanet = isNetChainOK()
	if chinanet==False:
		ct=ct+1
		if ct<10:
			connet()

connet()

rec_buff = ''
rec_buff2 = ''
time_count = 0


ser = serial.Serial('/dev/ttyTHS1',115200)
ser.flushInput()
rec_buff = ''
def send_at(command,back,timeout):
	rec_buff = ''
	ser.write((command+'\r\n').encode())
	time.sleep(timeout)
	if ser.inWaiting():
		time.sleep(0.01 )
		rec_buff = ser.read(ser.inWaiting())
	if rec_buff != '':
		if back not in rec_buff.decode():
			print(command + ' ERROR')
			print(command + ' back:\t' + rec_buff.decode())
			return 0,'none'
		else:
			return 1,rec_buff.decode() 
	else:
		print(command+' is not ready')
		return 0,'none'

class ThreadXMLRPCServer(ThreadingMixIn, SimpleXMLRPCServer):
    pass

# 调用函数1
def getgps(str):
	answer,gps = send_at('AT+CGPSINFO','+CGPSINFO: ',0.5)
	if 1 == answer:
	    return gps
	else:
		send_at('AT+CGPS=1,1','OK',1)
		return "0"

if __name__ == '__main__':
	server = ThreadXMLRPCServer(('localhost', 8888)) # 初始化
	server.register_function(getgps, "getgps") # 注册函数1

	print ("Listening for Client")
	rec_buff = ''

	
	time.sleep(2)

	answer = 0
	print('Start GPS session...')
	rec_buff = ''
	send_at('AT+CGPS=1,1','OK',1)
	time.sleep(2)

	count=0
	while count<10:
		count=count+1
		answer,gps = send_at('AT+CGPSINFO','+CGPSINFO: ',1)
		if 1 == answer:
			answer = 0
			if ',,,,,,' in rec_buff:
				print('GPS is not ready')
				time.sleep(5)
				send_at('AT+CGPS=1,1','OK',1)
			else:
				print(gps)
		else:
			time.sleep(1)
			send_at('AT+CGPS=1,1','OK',1)
			
		time.sleep(1.5)

	

	server.serve_forever() # 保持等待调用状态
