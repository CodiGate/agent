ARG BUILD_FROM
# Set by Home Assistant to the add-on version (config.yaml), which is the agent version.
ARG BUILD_VERSION
FROM ghcr.io/codigate/agent:v${BUILD_VERSION} AS agent

FROM ${BUILD_FROM}
COPY --from=agent /usr/local/bin/codigate-agent /usr/bin/codigate-agent
COPY run.sh /run.sh
RUN chmod a+x /run.sh
CMD ["/run.sh"]
