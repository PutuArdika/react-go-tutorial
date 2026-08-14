import { createSystem, defaultConfig, defineConfig } from "@chakra-ui/react";

const config = defineConfig({
    globalCss: {
        body: {
            backgroundColor: { base: "gray.500", _dark: "gray.800" },
        },
    },
});

const theme = createSystem(defaultConfig, config);

export default theme;