FROM eclipse-temurin:21
EXPOSE 25565
RUN useradd -ms /bin/bash minecraft -u {{ output.builtin.steps.userid.userid }}
USER minecraft
