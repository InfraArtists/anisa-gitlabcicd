#!/bin/bash

date >> /tmp/test3.txt
echo "for test..." >> /tmp/test3.txt
echo "****************** Start deploy application ****************" >> /tmp/test3.txt
echo `date +%Y-%m-%d` >> /tmp/test3.txt
echo deploying application was successful >> /tmp/test3.txt
sleep 5
echo `date +%Y-%m-%d` >> /tmp/test3.txt
echo "+++++++++++++++++++ End deploy application +++++++++++++++++++" >> /tmp/test3.txt

