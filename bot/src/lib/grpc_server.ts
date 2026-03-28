import * as grpc from '@grpc/grpc-js';
import * as protoLoader from '@grpc/proto-loader';
import path from 'path';
import { Client, EmbedBuilder, TextChannel } from 'discord.js';

const PROTO_PATH = path.resolve(__dirname, '../../../proto/worker.proto');

const packageDefinition = protoLoader.loadSync(PROTO_PATH, {
    keepCase: true, longs: String, enums: String, defaults: true, oneofs: true
});
const protoDescriptor = grpc.loadPackageDefinition(packageDefinition) as any;
const workerProto = protoDescriptor.worker;

// Export an initialization function that takes the Discord Client instance
export function startGrpcServer(discordClient: Client) {
    const server = new grpc.Server();

    server.addService(workerProto.Coordinator.service, {
        
        SendTestPayload: async (call: any, callback: any) => {
            const request = call.request;
            console.log(`[gRPC] Received payload from ${request.node_name}`);

            // Output the payload to the designated Admin channel
            const adminChannelId = process.env.ADMIN_CHANNEL_ID!;
            const channel = discordClient.channels.cache.get(adminChannelId) as TextChannel;
            
            if (channel && channel.isTextBased()) {
                const embed = new EmbedBuilder()
                    .setColor('Green')
                    .setTitle('📡 Node Payload Received')
                    .addFields(
                        { name: 'Node Name', value: request.node_name, inline: true },
                        { name: 'Tailscale IP', value: request.tailscale_ip, inline: true },
                        { name: 'Message', value: `\`\`\`${request.message}\`\`\`` }
                    )
                    .setTimestamp();
                    
                await channel.send({ embeds: [embed] });
            }

            // Respond back to the Go Client
            callback(null, { 
                success: true, 
                acknowledgement: `Bot received your message loud and clear.` 
            });
        }
    });

    // Bind to 0.0.0.0 on the VPS. 
    // SECURITY: The Tailscale interface and ACLs ensure only nodes on the Tailnet can actually reach this.
    server.bindAsync('0.0.0.0:50051', grpc.ServerCredentials.createInsecure(), (err, port) => {
        if (err) {
            console.error(err);
            return;
        }
        console.log(`🚀 gRPC Coordinator listening on port ${port}`);
        server.start();
    });
}