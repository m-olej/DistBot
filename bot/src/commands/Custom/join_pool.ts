import { SlashCommandBuilder, CommandInteraction, EmbedBuilder, TextChannel } from 'discord.js';
import axios from 'axios';

// Ensure these are in your .env file
const TAILSCALE_API_KEY = process.env.TAILSCALE_API_KEY!;
const TAILNET_NAME = process.env.TAILNET_NAME!; // e.g., "john.github" or your org name

export default {
    data: new SlashCommandBuilder()
        .setName('join-pool')
        .setDescription('Generate a dynamic, ephemeral worker node key'),
        
    async execute(interaction: CommandInteraction) {
        await interaction.deferReply({ ephemeral: true });

        try {
            // Call Tailscale API to generate a one-time Ephemeral Key
            const response = await axios.post(
                `https://api.tailscale.com/api/v2/tailnet/${TAILNET_NAME}/keys`,
                {
                    capabilities: {
                        devices: {
                            create: {
                                reusable: false,
                                ephemeral: true,
                                preauthorized: true,
                                tags: ["tag:worker"]
                            }
                        }
                    }
                },
                {
                    headers: { 'Authorization': `Bearer ${TAILSCALE_API_KEY}` }
                }
            );

            const authKey = response.data.key;

            // Send the key privately to the user
            await interaction.editReply(`✅ **Your Node Key is ready.**\nRun this command in your terminal:\n\`\`\`bash\ngo run main.go -authkey ${authKey}\n\`\`\`\n*Note: This key can only be used once and expires automatically.*`);

            // LOGGING: Send an audit log to your admin channel
            const adminChannelId = process.env.ADMIN_CHANNEL_ID!;
            const channel = interaction.client.channels.cache.get(adminChannelId) as TextChannel;
            
            if (channel && channel.isTextBased()) {
                const embed = new EmbedBuilder()
                    .setColor('Blurple')
                    .setTitle('🔑 New Worker Key Provisioned')
                    .setDescription(`User <@${interaction.user.id}> requested a new ephemeral Tailscale key.`)
                    .setTimestamp();
                await channel.send({ embeds: [embed] });
            }

        } catch (error) {
            console.error("Tailscale API Error:", error);
            await interaction.editReply("❌ Failed to communicate with the Tailscale Control Plane.");
        }
    }
};