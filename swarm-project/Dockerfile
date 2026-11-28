FROM ubuntu:24.04

WORKDIR /user/src/app

COPY . .

RUN apt-get update && apt-get install -y curl

RUN chmod +x loop_script.sh

CMD ["./loop_script.sh"]

