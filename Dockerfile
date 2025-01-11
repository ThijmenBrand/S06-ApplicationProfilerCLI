FROM eclipse-temurin:21
EXPOSE 25565
RUN useradd -ms /bin/bash minecraft -u 999
USER minecraft
COPY --chown=minecraft tmp/[/usr/local/games/minecraft_server/Java] .
CMD ["java", "-jar", "server.jar"]
