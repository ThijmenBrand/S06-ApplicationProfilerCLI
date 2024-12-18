FROM eclipse-temurin:21
EXPOSE 25565
RUN useradd -ms /bin/bash minecraft -u 999
WORKDIR /usr/local/games/minecraft_server/Java
COPY --chown=minecraft tmp .
USER minecraft
CMD ["java", "-Xmx1024M", "-Xms1024M", "-jar", "server.jar", "nogui"]
