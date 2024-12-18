#setup the base image and basic configurations
FROM {{ BaseImage }}:{{ BaseImageTag }} as base
EXPOSE {{ Port }}

RUN useradd -ms /bin/bash {{ UserName }} -u {{ UserId }}
USER {{ UserName }}

WORKDIR /app

COPY --chown={{ UserName }}:{{ UserName }} {{ ProgramFiles }} .

CMD [{{ Command }}]
